package electromagnetism

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func electrostaticsConcepts() []emGen {
	return []emGen{
		{id: "em.estat.coulomb_law", label: "lei de Coulomb e superposição de cargas puntiformes", gen: genCoulombLaw},
		{id: "em.estat.electric_field", label: "Campo elétrico e linhas de campo", gen: genElectricField},
		{id: "em.estat.gauss_law", label: "Lei de Gauss para o fluxo elétrico", gen: genGaussLaw},
		{id: "em.estat.electric_potential", label: "Potencial elétrico e campos eletrostáticos conservativos", gen: genElectricPotential},
		{id: "em.estat.poisson_laplace", label: "Equações de Poisson e Laplace na eletrostática", gen: genPoissonLaplace},
		{id: "em.estat.energy_electrostatic", label: "Energia potencial eletrostática e densidade de energia do campo", gen: genEnergyElectrostatic},
		{id: "em.estat.conductors_shielding", label: "Equilíbrio eletrostático em condutores e blindagem", gen: genConductorsShielding},
		{id: "em.estat.uniqueness_boundary", label: "Teoremas de unicidade para potenciais eletrostáticos", gen: genUniquenessBoundary},
		{id: "em.estat.method_of_images", label: "Método das imagens na eletrostática", gen: genMethodOfImages},
		{id: "em.estat.multipole_expansion", label: "Expansão multipolar e dipolos elétricos", gen: genMultipoleExpansion},
	}
}

func genCoulombLaw(kp int) generator.Problem {
	switch kp {
	case 1:
		q1 := randRange(2, 45)
		q2 := randRange(2, 45)
		rCm := randRange(10, 65)
		rM := float64(rCm) / 100.0
		ans := constKe * (float64(q1) * 1e-6) * (float64(q2) * 1e-6) / (rM * rM)
		ansStr := fmt2(ans)
		return makeProblem("estat_coulomb_pair", kp,
			fmt.Sprintf(`Duas cargas puntiformes estacionárias $q_1 = %d\,\mu\text{C}$ e $q_2 = %d\,\mu\text{C}$ estão no vácuo separadas por %d cm. Usando $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$, calcule o módulo da força eletrostática entre elas em newtons. Arredonde para 2 casas decimais.`, q1, q2, rCm),
			ansStr,
			fmt.Sprintf(`Converta a separação para %s m e aplique a lei de Coulomb $F = k_e |q_1 q_2| / r^2 = (9 \times 10^9)(%d \times 10^{-6})(%d \times 10^{-6}) / (%s)^2 = %s$ N.`, fmt2(rM), q1, q2, fmt2(rM), ansStr),
			physicsMeta{
				unit: "N", dimension: "M L T^-2",
				signConvention: "módulo da força repulsiva central ao longo da linha que une as cargas",
				coordinates:    "separação radial 1D r > 0 no vácuo",
				modelValidity:  "cargas puntiformes em repouso no vácuo (limite eletrostático v << c)",
				limitingCase:   "F -> 0 quando r -> infinito; F escala como 1/r^2",
			},
			map[string]string{"q1_uC": strconv.Itoa(q1), "q2_uC": strconv.Itoa(q2), "r_cm": strconv.Itoa(rCm)},
		)
	case 2:
		q0 := randRange(2, 16)
		q1 := randRange(4, 40)
		q2 := randRange(2, 36)
		d1 := randRange(1, 6)
		d2 := randRange(1, 6)
		for q1*d2*d2 == q2*d1*d1 {
			q1 = randRange(4, 40)
		}
		// q0 at x=0, q1 at x=-d1 pushes +x, q2 at x=+d2 pushes -x. Force in mN = 9 * q0 * (q1/d1^2 - q2/d2^2)
		fx := 9.0 * float64(q0) * (float64(q1)/float64(d1*d1) - float64(q2)/float64(d2*d2))
		ansStr := fmt2(fx)
		return makeProblem("estat_coulomb_collinear", kp,
			fmt.Sprintf(`Uma carga de prova $q_0 = %d\,\mu\text{C}$ está na origem do eixo $x$ entre $q_1 = %d\,\mu\text{C}$ em $x = -%d\text{ m}$ e $q_2 = %d\,\mu\text{C}$ em $x = +%d\text{ m}$. Tomando $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$ e $+x$ para a direita, encontre a componente da força resultante $F_x$ sobre $q_0$ em milinewtons (mN). Arredonde para 2 casas decimais.`, q0, q1, d1, q2, d2),
			ansStr,
			fmt.Sprintf(`A carga $q_1$ repele $q_0$ no sentido $+x$ com $F_{1x} = 9 q_0 q_1 / d_1^2$ mN, enquanto $q_2$ repele $q_0$ no sentido $-x$ com $F_{2x} = -9 q_0 q_2 / d_2^2$ mN. A superposição dá $F_x = 9(%d)(%d/%d - %d/%d) = %s$ mN.`, q0, q1, d1*d1, q2, d2*d2, ansStr),
			physicsMeta{
				unit: "mN", dimension: "M L T^-2",
				signConvention: "+x aponta para a direita; a força repulsiva da carga à esquerda é positiva e da carga à direita é negativa",
				coordinates:    "eixo cartesiano x unidimensional com carga de prova na origem",
				modelValidity:  "superposição linear de cargas puntiformes estáticas no vácuo",
				limitingCase:   "F_x = 0 quando q_1/d_1^2 = q_2/d_2^2",
			},
			map[string]string{"q0_uC": strconv.Itoa(q0), "q1_uC": strconv.Itoa(q1), "q2_uC": strconv.Itoa(q2), "d1_m": strconv.Itoa(d1), "d2_m": strconv.Itoa(d2)},
		)
	default:
		q0 := randRange(2, 16)
		q1 := randRange(3, 35)
		q2 := randRange(3, 35)
		d1 := randRange(1, 5)
		d2 := randRange(1, 5)
		fx := 9.0 * float64(q0*q1) / float64(d1*d1)
		fy := 9.0 * float64(q0*q2) / float64(d2*d2)
		fnet := math.Hypot(fx, fy)
		ansStr := fmt2(fnet)
		return makeProblem("estat_coulomb_2d", kp,
			fmt.Sprintf(`Uma carga de prova $q_0 = %d\,\mu\text{C}$ está na origem $(0, 0)$ no vácuo. A carga fonte $q_1 = %d\,\mu\text{C}$ está em $(-%d\text{ m}, 0)$ e a carga fonte $q_2 = %d\,\mu\text{C}$ está em $(0, -%d\text{ m})$. Usando $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$, calcule o módulo da força eletrostática resultante sobre $q_0$ em milinewtons (mN). Arredonde para 2 casas decimais.`, q0, q1, d1, q2, d2),
			ansStr,
			fmt.Sprintf(`As componentes ortogonais da força são $F_x = 9(%d)(%d)/%d^2 = %s$ mN e $F_y = 9(%d)(%d)/%d^2 = %s$ mN. Combinando por Pitágoras, obtém-se $F_{\text{net}} = \sqrt{F_x^2 + F_y^2} = %s$ mN.`, q0, q1, d1, fmt2(fx), q0, q2, d2, fmt2(fy), ansStr),
			physicsMeta{
				unit: "mN", dimension: "M L T^-2",
				signConvention: "módulo resultante positivo a partir de componentes cartesianas ortogonais",
				coordinates:    "plano cartesiano xy bidimensional com carga de prova na origem",
				modelValidity:  "superposição vetorial de cargas puntiformes estáticas no vácuo",
				limitingCase:   "reduz-se à força de uma única carga ao longo de +x quando q_2 -> 0",
			},
			map[string]string{"q0_uC": strconv.Itoa(q0), "q1_uC": strconv.Itoa(q1), "q2_uC": strconv.Itoa(q2), "d1_m": strconv.Itoa(d1), "d2_m": strconv.Itoa(d2)},
		)
	}
}

func genElectricField(kp int) generator.Problem {
	switch kp {
	case 1:
		qNc := randRange(5, 140)
		rCm := randRange(10, 95)
		rM := float64(rCm) / 100.0
		eVal := constKe * (float64(qNc) * 1e-9) / (rM * rM)
		ansStr := fmt2(eVal)
		return makeProblem("estat_efield_point", kp,
			fmt.Sprintf(`Uma carga puntiforme estacionária $q = %d\text{ nC}$ está no vácuo. Usando $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$, calcule o módulo do campo elétrico a uma distância de %d cm da carga em N/C. Arredonde para 2 casas decimais.`, qNc, rCm),
			ansStr,
			fmt.Sprintf(`Aplique $E = k_e |q| / r^2$ com $r = %s$ m e $q = %d \times 10^{-9}$ C, obtendo $E = (9 \times 10^9)(%d \times 10^{-9}) / (%s)^2 = %s$ N/C.`, fmt2(rM), qNc, qNc, fmt2(rM), ansStr),
			physicsMeta{
				unit: "N/C", dimension: "M L T^-3 I^-1",
				signConvention: "módulo do campo radial para fora para carga fonte positiva",
				coordinates:    "distância radial esférica r a partir do ponto fonte",
				modelValidity:  "carga puntiforme estática isolada no vácuo",
				limitingCase:   "E -> 0 quando r -> infinito",
			},
			map[string]string{"q_nC": strconv.Itoa(qNc), "r_cm": strconv.Itoa(rCm)},
		)
	case 2:
		qUc := randRange(2, 45)
		mMg := randRange(2, 40)
		eVm := randRange(12, 95)
		acc := float64(qUc*eVm) / float64(mMg)
		ansStr := fmt2(acc)
		return makeProblem("estat_efield_accel", kp,
			fmt.Sprintf(`Uma pequena conta carregada de massa %d mg e carga $q = %d\,\mu\text{C}$ é liberada do repouso em um campo elétrico horizontal uniforme de módulo %d V/m (desprezando gravidade e resistência do ar). Encontre o módulo de sua aceleração em $\text{m/s}^2$. Arredonde para 2 casas decimais.`, mMg, qUc, eVm),
			ansStr,
			fmt.Sprintf(`De $F = qE = ma$, a aceleração é $a = qE/m = (%d \times 10^{-6}\text{ C})(%d\text{ V/m}) / (%d \times 10^{-6}\text{ kg}) = %s$ $\text{m/s}^2$.`, qUc, eVm, mMg, ansStr),
			physicsMeta{
				unit: "m/s^2", dimension: "L T^-2",
				signConvention: "carga positiva acelera no sentido de E",
				coordinates:    "eixo unidimensional alinhado com o campo uniforme E",
				modelValidity:  "partícula não relativística em campo elétrico uniforme sem resistência do ar",
				limitingCase:   "a -> 0 quando E -> 0 ou q -> 0",
			},
			map[string]string{"m_mg": strconv.Itoa(mMg), "q_uC": strconv.Itoa(qUc), "E_Vm": strconv.Itoa(eVm)},
		)
	default:
		qUc := randRange(2, 50)
		rCm := randRange(10, 65)
		zCm := randRange(10, 65)
		rM := float64(rCm) / 100.0
		zM := float64(zCm) / 100.0
		eKn := (constKe * (float64(qUc) * 1e-6) * zM / math.Pow(zM*zM+rM*rM, 1.5)) / 1000.0
		ansStr := fmt2(eKn)
		return makeProblem("estat_efield_ring", kp,
			fmt.Sprintf(`Um anel circular fino de raio %d cm carrega uniformemente uma carga $Q = %d\,\mu\text{C}$ no vácuo. Usando $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$, calcule o módulo do campo elétrico axial a uma distância $z = %d\text{ cm}$ ao longo do eixo de simetria em kN/C. Arredonde para 2 casas decimais.`, rCm, qUc, zCm),
			ansStr,
			fmt.Sprintf(`Use a fórmula do anel no eixo $E_z = k_e Q z / (z^2 + R^2)^{3/2}$ com $R = %s$ m e $z = %s$ m, obtendo $E_z = %s$ kN/C.`, fmt2(rM), fmt2(zM), ansStr),
			physicsMeta{
				unit: "kN/C", dimension: "M L T^-3 I^-1",
				signConvention: "o campo axial aponta ao longo de +z, afastando-se de um anel positivo",
				coordinates:    "eixo de simetria cilíndrica z perpendicular ao plano do anel",
				modelValidity:  "anel circular fino uniformemente carregado no vácuo",
				limitingCase:   "E_z -> 0 em z = 0; E_z -> k_e Q / z^2 para z >> R",
			},
			map[string]string{"R_cm": strconv.Itoa(rCm), "Q_uC": strconv.Itoa(qUc), "z_cm": strconv.Itoa(zCm)},
		)
	}
}

func genGaussLaw(kp int) generator.Problem {
	switch kp {
	case 1:
		eField := randRange(15, 180)
		area := randRange(2, 40)
		theta := randRange(10, 80)
		flux := float64(eField*area) * math.Cos(deg2rad(float64(theta)))
		ansStr := fmt2(flux)
		return makeProblem("estat_gauss_tilted_flux", kp,
			fmt.Sprintf(`Um campo elétrico uniforme de módulo %d N/C atravessa uma superfície plana de área %d $\text{m}^2$ cujo vetor unitário normal para fora faz um ângulo de %d graus com o campo. Calcule o fluxo elétrico através da superfície em $\text{N}\cdot\text{m}^2/\text{C}$. Arredonde para 2 casas decimais.`, eField, area, theta),
			ansStr,
			fmt.Sprintf(`O fluxo elétrico é $\Phi_E = E A \cos\theta = (%d)(%d)\cos(%d^\circ) = %s$ $\text{N}\cdot\text{m}^2/\text{C}$.`, eField, area, theta, ansStr),
			physicsMeta{
				unit: "N m^2/C", dimension: "M L^3 T^-3 I^-1",
				signConvention: "fluxo positivo quando E tem componente ao longo da normal externa n-chapéu",
				coordinates:    "superfície plana com ângulo teta entre E e a normal à superfície",
				modelValidity:  "campo elétrico uniforme através de uma área plana",
				limitingCase:   "Phi_E = E A em theta = 0; Phi_E = 0 em theta = 90 graus",
			},
			map[string]string{"E_NC": strconv.Itoa(eField), "A_m2": strconv.Itoa(area), "theta_deg": strconv.Itoa(theta)},
		)
	case 2:
		q1 := randRange(10, 95)
		q2 := randRange(-45, 65)
		if q1+q2 == 0 {
			q2 += 5
		}
		qExt := randRange(5, 60)
		flux := float64(q1+q2) * 1e-9 / constEps0
		ansStr := fmt2(flux)
		return makeProblem("estat_gauss_enclosed_flux", kp,
			fmt.Sprintf(`Uma superfície gaussiana fechada no vácuo envolve duas cargas puntiformes $q_1 = %d\text{ nC}$ e $q_2 = %d\text{ nC}$, enquanto uma terceira carga $q_{\text{ext}} = %d\text{ nC}$ está fora da superfície. Usando $\varepsilon_0 = 8.854 \times 10^{-12}\text{ C}^2/(\text{N}\cdot\text{m}^2)$, encontre o fluxo elétrico líquido para fora através da superfície fechada em $\text{N}\cdot\text{m}^2/\text{C}$. Arredonde para 2 casas decimais.`, q1, q2, qExt),
			ansStr,
			fmt.Sprintf(`Apenas as cargas envolvidas contribuem para o fluxo gaussiano total: $Q_{\text{enc}} = %d + (%d) = %d$ nC. Dividindo por $\varepsilon_0 = 8.854 \times 10^{-12}$ obtém-se $\Phi_E = Q_{\text{enc}} / \varepsilon_0 = %s$ $\text{N}\cdot\text{m}^2/\text{C}$.`, q1, q2, q1+q2, ansStr),
			physicsMeta{
				unit: "N m^2/C", dimension: "M L^3 T^-3 I^-1",
				signConvention: "a normal para fora é positiva; carga líquida envolvida positiva produz fluxo para fora",
				coordinates:    "superfície 3D fechada orientável envolvendo cargas discretas",
				modelValidity:  "lei de Gauss exata no vácuo independentemente da geometria da superfície",
				limitingCase:   "cargas externas contribuem com fluxo líquido zero; Phi_E = 0 se Q_enc = 0",
			},
			map[string]string{"q1_nC": strconv.Itoa(q1), "q2_nC": strconv.Itoa(q2), "qext_nC": strconv.Itoa(qExt)},
		)
	default:
		rBig := randRange(25, 85)
		rSmall := randRange(5, rBig-5)
		rhoUc := randRange(2, 50)
		eKv := (float64(rhoUc) * 1e-6 * (float64(rSmall) / 100.0) / (3.0 * constEps0)) / 1000.0
		ansStr := fmt2(eKv)
		return makeProblem("estat_gauss_sphere_inside", kp,
			fmt.Sprintf(`Uma esfera isolante sólida de raio %d cm possui densidade volumétrica de carga uniforme $\rho = %d\,\mu\text{C/m}^3$. Usando $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$, calcule o módulo do campo elétrico no raio interno $r = %d\text{ cm}$ em kV/m. Arredonde para 2 casas decimais.`, rBig, rhoUc, rSmall),
			ansStr,
			fmt.Sprintf(`Dentro de uma esfera uniformemente carregada, a lei de Gauss fornece $E(r) = \rho r / (3\varepsilon_0)$. Substituindo $\rho = %d \times 10^{-6}$ $\text{C/m}^3$ e $r = %s$ m obtém-se $E = %s$ kV/m.`, rhoUc, fmt2(float64(rSmall)/100.0), ansStr),
			physicsMeta{
				unit: "kV/m", dimension: "M L T^-3 I^-1",
				signConvention: "campo elétrico radial para fora para densidade de carga positiva",
				coordinates:    "raio esférico r < R medido a partir do centro da esfera",
				modelValidity:  "esfera não condutora uniformemente carregada no vácuo",
				limitingCase:   "E(0) = 0 no centro; coincide com o campo de carga puntiforme externo em r = R",
			},
			map[string]string{"R_cm": strconv.Itoa(rBig), "rho_uCm3": strconv.Itoa(rhoUc), "r_cm": strconv.Itoa(rSmall)},
		)
	}
}

func genElectricPotential(kp int) generator.Problem {
	switch kp {
	case 1:
		q1 := randRange(3, 55)
		q2 := randNonZero(-45, 45)
		r1 := randRange(10, 80)
		r2 := randRange(10, 80)
		v := 900.0 * (float64(q1)/float64(r1) + float64(q2)/float64(r2))
		ansStr := fmt2(v)
		return makeProblem("estat_pot_superposition", kp,
			fmt.Sprintf(`Com $V(\infty) = 0$ e $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$, a carga puntiforme $q_1 = %d\text{ nC}$ está a %d cm do ponto $P$ e a carga puntiforme $q_2 = %d\text{ nC}$ está a %d cm do ponto $P$. Calcule o potencial elétrico líquido em $P$ em volts. Arredonde para 2 casas decimais.`, q1, r1, q2, r2),
			ansStr,
			fmt.Sprintf(`Potenciais escalares somam-se algebricamente: $V = k_e(q_1/r_1 + q_2/r_2) = 900(%d/%d + (%d)/%d) = %s$ V.`, q1, r1, q2, r2, ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "V(infinito) = 0; cargas positivas contribuem com potencial positivo",
				coordinates:    "distâncias radiais r_1 e r_2 até o ponto de observação P",
				modelValidity:  "cargas puntiformes estáticas no vácuo",
				limitingCase:   "V -> 0 quando as distâncias tendem ao infinito",
			},
			map[string]string{"q1_nC": strconv.Itoa(q1), "r1_cm": strconv.Itoa(r1), "q2_nC": strconv.Itoa(q2), "r2_cm": strconv.Itoa(r2)},
		)
	case 2:
		qUc := randRange(2, 45)
		vA := randRange(-60, 80)
		dv := randNonZero(-90, 120)
		vB := vA + dv
		work := qUc * (vB - vA)
		ansStr := strconv.Itoa(work)
		return makeProblem("estat_pot_work", kp,
			fmt.Sprintf(`Um agente externo move quase estaticamente uma carga $q = %d\,\mu\text{C}$ do ponto $A$ a potencial %d V para o ponto $B$ a potencial %d V. Calcule o trabalho realizado pelo agente externo em microjoules ($\mu\text{J}$). (insira um número exato)`, qUc, vA, vB),
			ansStr,
			fmt.Sprintf(`O trabalho externo é $W_{\text{ext}} = q(V_B - V_A) = (%d\,\mu\text{C})(%d - (%d)\text{ V}) = %s$ $\mu\text{J}$.`, qUc, vB, vA, ansStr),
			physicsMeta{
				unit: "uJ", dimension: "M L^2 T^-2",
				signConvention: "W_ext = +q(V_B - V_A); positivo ao mover carga positiva para potencial mais alto",
				coordinates:    "extremos A e B independentes do caminho em um campo eletrostático conservativo",
				modelValidity:  "transporte quase estático com variação nula de energia cinética",
				limitingCase:   "W_ext = 0 ao longo de qualquer superfície equipotencial onde V_B = V_A",
			},
			map[string]string{"q_uC": strconv.Itoa(qUc), "VA_V": strconv.Itoa(vA), "VB_V": strconv.Itoa(vB)},
		)
	default:
		a := randRange(2, 22)
		b := randNonZero(-18, 18)
		c := randRange(1, 15)
		x0 := randRange(1, 10)
		y0 := randRange(1, 10)
		ex := -(2*a*x0 + b*y0)
		ansStr := strconv.Itoa(ex)
		return makeProblem("estat_pot_gradient", kp,
			fmt.Sprintf(`Um potencial eletrostático no plano $xy$ é dado em volts por $V(x, y) = %d x^2 + (%d) x y + %d y^2$, com $x$ e $y$ em metros. Calcule a componente do campo elétrico $E_x$ em $(%d\text{ m}, %d\text{ m})$ em V/m. (insira um número exato)`, a, b, c, x0, y0),
			ansStr,
			fmt.Sprintf(`Derivando por $E_x = -\partial V / \partial x = -(2(%d)x + (%d)y)$ e substituindo $x = %d$ m e $y = %d$ m obtém-se $E_x = %s$ V/m.`, a, b, x0, y0, ansStr),
			physicsMeta{
				unit: "V/m", dimension: "M L T^-3 I^-1",
				signConvention: "E = -grad V aponta para o potencial elétrico decrescente",
				coordinates:    "plano cartesiano xy 2D em metros",
				modelValidity:  "campo eletrostático conservativo com rot E = 0",
				limitingCase:   "campo uniforme quando os termos quadráticos se anulam",
			},
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "x0": strconv.Itoa(x0), "y0": strconv.Itoa(y0)},
		)
	}
}

func genPoissonLaplace(kp int) generator.Problem {
	switch kp {
	case 1:
		a := randRange(-25, 25)
		b := randRange(-25, 25)
		c := randRange(-25, 25)
		if a+b+c == 0 {
			a += 3
		}
		ratio := -2 * (a + b + c)
		ansStr := strconv.Itoa(ratio)
		return makeProblem("estat_poisson_rho", kp,
			fmt.Sprintf(`Em uma região de carga espacial, o potencial eletrostático é $V(x, y, z) = (%d) x^2 + (%d) y^2 + (%d) z^2$ (volts, coordenadas em metros). Usando a equação de Poisson $\nabla^2 V = -\rho/\varepsilon_0$, encontre o valor constante de $\rho/\varepsilon_0$ em $\text{V/m}^2$. (insira um número exato)`, a, b, c),
			ansStr,
			fmt.Sprintf(`O laplaciano cartesiano é $\nabla^2 V = 2(%d) + 2(%d) + 2(%d) = %d$ $\text{V/m}^2$, então $\rho/\varepsilon_0 = -\nabla^2 V = %s$ $\text{V/m}^2$.`, a, b, c, 2*(a+b+c), ansStr),
			physicsMeta{
				unit: "V/m^2", dimension: "M L T^-3 I^-1 L^-1",
				signConvention: "rho/eps_0 = -laplaciano(V); carga positiva corresponde a laplaciano negativo",
				coordinates:    "Cartesiano 3D (x, y, z) em metros",
				modelValidity:  "equação de Poisson estática no vácuo",
				limitingCase:   "reduz-se à equação de Laplace quando a + b + c = 0",
			},
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c)},
		)
	case 2:
		v1 := randRange(-40, 80)
		dv := randRange(15, 180)
		v2 := v1 + dv
		dCm := randRange(10, 65)
		xCm := randRange(2, dCm-2)
		vx := float64(v1) + float64(v2-v1)*float64(xCm)/float64(dCm)
		ansStr := fmt2(vx)
		return makeProblem("estat_laplace_plates", kp,
			fmt.Sprintf(`Duas grandes placas condutoras paralelas separadas por uma região sem carga estão em $x = 0$ (mantida a %d V) e $x = %d\text{ cm}$ (mantida a %d V). Resolvendo a equação de Laplace unidimensional, calcule o potencial elétrico em $x = %d\text{ cm}$ em volts. Arredonde para 2 casas decimais.`, v1, dCm, v2, xCm),
			ansStr,
			fmt.Sprintf(`No espaço unidimensional sem carga, $d^2 V/dx^2 = 0$ fornece a interpolação linear $V(x) = %d + (%d - (%d))(%d/%d) = %s$ V.`, v1, v2, v1, xCm, dCm, ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "o potencial aumenta linearmente da placa 1 para a placa 2",
				coordinates:    "coordenada cartesiana 1D x perpendicular às placas paralelas",
				modelValidity:  "região sem carga com efeito de borda desprezível",
				limitingCase:   "V(0) = V_1 e V(d) = V_2 nas fronteiras",
			},
			map[string]string{"V1_V": strconv.Itoa(v1), "V2_V": strconv.Itoa(v2), "d_cm": strconv.Itoa(dCm), "x_cm": strconv.Itoa(xCm)},
		)
	default:
		a := randRange(3, 45)
		b := randNonZero(-40, 40)
		d := randRange(2, 35)
		c := -(a + b)
		ansStr := strconv.Itoa(c)
		return makeProblem("estat_laplace_harmonic", kp,
			fmt.Sprintf(`Um potencial de armadilha quadrupolar no espaço sem carga tem a forma $V(x, y, z) = %d x^2 + (%d) y^2 + c z^2 + %d x y$ (volts, coordenadas em metros). Qual valor do coeficiente $c$ (em $\text{V/m}^2$) faz $V$ satisfazer a equação de Laplace $\nabla^2 V = 0$? (insira um número exato)`, a, b, d),
			ansStr,
			fmt.Sprintf(`O termo misto $xy$ tem derivadas parciais segundas puras nulas, então $\nabla^2 V = 2(%d) + 2(%d) + 2c = 0$, resultando em $c = -(%d + (%d)) = %s$ $\text{V/m}^2$.`, a, b, a, b, ansStr),
			physicsMeta{
				unit: "V/m^2", dimension: "M T^-3 I^-1",
				signConvention: "o equilíbrio harmônico exige que a soma dos coeficientes quadráticos puros se anule",
				coordinates:    "Cartesiano 3D (x, y, z)",
				modelValidity:  "região sem fontes regida pela equação de Laplace",
				limitingCase:   "armadilha de sela 2D recuperada quando c = 0 e b = -a",
			},
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "d": strconv.Itoa(d)},
		)
	}
}

func genEnergyElectrostatic(kp int) generator.Problem {
	switch kp {
	case 1:
		q1 := randRange(2, 28)
		q2 := randRange(2, 28)
		q3 := -randRange(2, 28)
		aCm := randRange(15, 95)
		uMj := 900.0 * float64(q1*q2+q1*q3+q2*q3) / float64(aCm)
		ansStr := fmt2(uMj)
		return makeProblem("estat_energy_assembly", kp,
			fmt.Sprintf(`Três cargas puntiformes $q_1 = %d\,\mu\text{C}$, $q_2 = %d\,\mu\text{C}$ e $q_3 = %d\,\mu\text{C}$ estão nos vértices de um triângulo equilátero de lado %d cm no vácuo. Usando $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$, calcule a energia eletrostática total de montagem $U$ em milijoules (mJ). Arredonde para 2 casas decimais.`, q1, q2, q3, aCm),
			ansStr,
			fmt.Sprintf(`Some os três pares não ordenados: $q_1 q_2 + q_1 q_3 + q_2 q_3 = %d$ $\mu\text{C}^2$. Com $a = %s$ m, $U = k_e(q_1 q_2 + q_1 q_3 + q_2 q_3)/a = %s$ mJ.`, q1*q2+q1*q3+q2*q3, fmt2(float64(aCm)/100.0), ansStr),
			physicsMeta{
				unit: "mJ", dimension: "M L^2 T^-2",
				signConvention: "U = 0 na separação mútua infinita; U negativo indica uma configuração ligada",
				coordinates:    "triângulo equilátero de lado a no vácuo",
				modelValidity:  "energia de interação entre cargas puntiformes, excluindo a autoenergia",
				limitingCase:   "U -> 0 quando o comprimento do lado a -> infinito",
			},
			map[string]string{"q1_uC": strconv.Itoa(q1), "q2_uC": strconv.Itoa(q2), "q3_uC": strconv.Itoa(q3), "a_cm": strconv.Itoa(aCm)},
		)
	case 2:
		exKv := randRange(12, 98)
		eyKv := randRange(12, 98)
		eSq := float64(exKv*exKv+eyKv*eyKv) * 1e6
		uMjM3 := 0.5 * constEps0 * eSq * 1e3
		ansStr := fmt2(uMjM3)
		return makeProblem("estat_energy_density", kp,
			fmt.Sprintf(`Em um ponto no vácuo, o campo elétrico tem componentes ortogonais $E_x = %d\text{ kV/m}$ e $E_y = %d\text{ kV/m}$. Usando $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$, calcule a densidade de energia do campo eletrostático $u_E$ em $\text{mJ/m}^3$. Arredonde para 2 casas decimais.`, exKv, eyKv),
			ansStr,
			fmt.Sprintf(`O quadrado do módulo do campo é $E^2 = (%d^2 + %d^2) \times 10^6$ $\text{V}^2/\text{m}^2$. Substituindo em $u_E = \frac{1}{2}\varepsilon_0 E^2$ obtém-se %s $\text{mJ/m}^3$.`, exKv, eyKv, ansStr),
			physicsMeta{
				unit: "mJ/m^3", dimension: "M L^-1 T^-2",
				signConvention: "a densidade de energia do campo é estritamente não negativa",
				coordinates:    "componentes do campo cartesiano 2D em um ponto no vácuo",
				modelValidity:  "eletrostática linear no vácuo",
				limitingCase:   "u_E -> 0 quadraticamente quando E -> 0",
			},
			map[string]string{"Ex_kVm": strconv.Itoa(exKv), "Ey_kVm": strconv.Itoa(eyKv)},
		)
	default:
		qUc := randRange(2, 65)
		rCm := randRange(10, 95)
		uMj := 450.0 * float64(qUc*qUc) / float64(rCm)
		ansStr := fmt2(uMj)
		return makeProblem("estat_energy_shell", kp,
			fmt.Sprintf(`Uma casca condutora esférica isolada de raio %d cm carrega carga total $Q = %d\,\mu\text{C}$ no vácuo. Usando $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$, calcule a energia eletrostática total armazenada em seu campo elétrico em milijoules (mJ). Arredonde para 2 casas decimais.`, rCm, qUc),
			ansStr,
			fmt.Sprintf(`Integrando $\frac{1}{2}\varepsilon_0 E^2$ de $r = R$ até o infinito obtém-se $U = k_e Q^2 / (2R)$. Com $R = %s$ m e $Q = %d \times 10^{-6}$ C, $U = %s$ mJ.`, fmt2(float64(rCm)/100.0), qUc, ansStr),
			physicsMeta{
				unit: "mJ", dimension: "M L^2 T^-2",
				signConvention: "autoenergia positiva armazenada no campo radial exterior",
				coordinates:    "simetria esférica em torno do centro da casca",
				modelValidity:  "esfera condutora isolada no vácuo",
				limitingCase:   "U -> infinito quando R -> 0 (divergência clássica da autoenergia de carga puntiforme)",
			},
			map[string]string{"R_cm": strconv.Itoa(rCm), "Q_uC": strconv.Itoa(qUc)},
		)
	}
}

func genConductorsShielding(kp int) generator.Problem {
	switch kp {
	case 1:
		qNc := randRange(8, 150)
		aCm2 := randRange(10, 95)
		sigma := (float64(qNc) * 1e-9) / (float64(aCm2) * 1e-4)
		eKv := (sigma / constEps0) / 1000.0
		ansStr := fmt2(eKv)
		return makeProblem("estat_cond_surface_field", kp,
			fmt.Sprintf(`Uma superfície condutora metálica plana carrega carga uniforme $Q = %d\text{ nC}$ distribuída sobre uma área de %d $\text{cm}^2$ em equilíbrio eletrostático. Usando $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$, calcule o módulo do campo elétrico logo fora do condutor em kV/m. Arredonde para 2 casas decimais.`, qNc, aCm2),
			ansStr,
			fmt.Sprintf(`A densidade superficial de carga é $\sigma = Q/A = (%d \times 10^{-9}\text{ C})/(%d \times 10^{-4}\text{ m}^2)$. Logo fora de um condutor, $E = \sigma/\varepsilon_0 = %s$ kV/m.`, qNc, aCm2, ansStr),
			physicsMeta{
				unit: "kV/m", dimension: "M L T^-3 I^-1",
				signConvention: "o campo aponta estritamente ao longo da normal externa à superfície para sigma positivo",
				coordinates:    "coordenada normal externa local na superfície do condutor",
				modelValidity:  "condutor ideal em equilíbrio eletrostático (E = 0 no interior)",
				limitingCase:   "o dobro do campo sigma/(2 eps_0) de uma folha isolante isolada",
			},
			map[string]string{"Q_nC": strconv.Itoa(qNc), "A_cm2": strconv.Itoa(aCm2)},
		)
	case 2:
		qShell := randRange(-75, 95)
		qa := randRange(-45, 65)
		qb := randRange(-45, 65)
		if qShell+qa+qb == 0 {
			qShell += 7
		}
		qOuter := qShell + qa + qb
		ansStr := strconv.Itoa(qOuter)
		return makeProblem("estat_cond_cavity", kp,
			fmt.Sprintf(`Uma casca condutora oca com carga líquida $Q_{\text{shell}} = %d\,\mu\text{C}$ envolve uma cavidade interior contendo duas cargas puntiformes $q_a = %d\,\mu\text{C}$ e $q_b = %d\,\mu\text{C}$. Em equilíbrio eletrostático, qual é a carga induzida na superfície externa da casca condutora em $\mu\text{C}$? (insira um número exato)`, qShell, qa, qb),
			ansStr,
			fmt.Sprintf(`O campo nulo no interior da parede condutora força $q_{\text{inner}} = -(q_a + q_b) = %d$ $\mu\text{C}$. A conservação de carga dá $q_{\text{outer}} = Q_{\text{shell}} - q_{\text{inner}} = %d + (%d) + (%d) = %s$ $\mu\text{C}$.`, -(qa+qb), qShell, qa, qb, ansStr),
			physicsMeta{
				unit: "uC", dimension: "I T",
				signConvention: "carga algébrica com sinal conservada entre as superfícies interna e externa",
				coordinates:    "superfície gaussiana embutida na parede condutora",
				modelValidity:  "casca condutora fechada em equilíbrio eletrostático",
				limitingCase:   "q_outer = Q_shell quando a cavidade está vazia (q_a + q_b = 0)",
			},
			map[string]string{"Qshell_uC": strconv.Itoa(qShell), "qa_uC": strconv.Itoa(qa), "qb_uC": strconv.Itoa(qb)},
		)
	default:
		r1 := randRange(3, 32)
		r2 := randRange(3, 32)
		if r2 == r1 {
			r2++
		}
		q1 := randRange(10, 80)
		q2 := randRange(-20, 75)
		if q1+q2 == 0 {
			q1 += 9
		}
		q1Final := float64(q1+q2) * float64(r1) / float64(r1+r2)
		ansStr := fmt2(q1Final)
		return makeProblem("estat_cond_sharing", kp,
			fmt.Sprintf(`Duas esferas condutoras muito afastadas, de raios $R_1 = %d\text{ cm}$ e $R_2 = %d\text{ cm}$, possuem inicialmente cargas $Q_1 = %d\,\mu\text{C}$ e $Q_2 = %d\,\mu\text{C}$. Elas são conectadas por um fio condutor fino até que o equilíbrio eletrostático seja atingido. Encontre a carga final na esfera 1 em $\mu\text{C}$. Arredonde para 2 casas decimais.`, r1, r2, q1, q2),
			ansStr,
			fmt.Sprintf(`Igualando os potenciais $k_e q_1'/R_1 = k_e q_2'/R_2$ com carga total $Q_{\text{tot}} = %d$ $\mu\text{C}$ obtém-se $q_1' = Q_{\text{tot}} R_1 / (R_1 + R_2) = (%d)(%d)/(%d + %d) = %s$ $\mu\text{C}$.`, q1+q2, q1+q2, r1, r1, r2, ansStr),
			physicsMeta{
				unit: "uC", dimension: "I T",
				signConvention: "carga final com sinal compartilhando o sinal da carga total",
				coordinates:    "raios esféricos isolados R_1, R_2 com separação >> R_1 + R_2",
				modelValidity:  "capacitância mútua desprezível entre esferas distantes",
				limitingCase:   "divisão igual Q_tot/2 quando R_1 = R_2",
			},
			map[string]string{"R1_cm": strconv.Itoa(r1), "R2_cm": strconv.Itoa(r2), "Q1_uC": strconv.Itoa(q1), "Q2_uC": strconv.Itoa(q2)},
		)
	}
}

func genUniquenessBoundary(kp int) generator.Problem {
	switch kp {
	case 1:
		a := randRange(2, 16)
		b := randNonZero(-15, 15)
		c := randNonZero(-15, 15)
		v0 := randRange(10, 90)
		x0 := randRange(1, 8)
		y0 := randRange(1, 8)
		r := randRange(1, 5)
		vCenter := a*(x0*x0-y0*y0) + b*x0 + c*y0 + v0
		ansStr := strconv.Itoa(vCenter)
		return makeProblem("estat_uniq_mean_value", kp,
			fmt.Sprintf(`Em uma região livre de cargas, o potencial harmônico é $V(x, y) = %d(x^2 - y^2) + (%d)x + (%d)y + %d$ (volts, coordenadas em metros). Pelo teorema do valor médio para funções harmônicas, qual é o valor médio exato de $V$ sobre uma esfera de raio %d m centrada em $(%d\text{ m}, %d\text{ m}, 0)$ em volts? (insira um número exato)`, a, b, c, v0, r, x0, y0),
			ansStr,
			fmt.Sprintf(`Como $\nabla^2 V = 2(%d) - 2(%d) = 0$, o teorema do valor médio esférico garante que a média na superfície é igual ao valor no centro $V(%d, %d) = %s$ V, independente do raio %d m.`, a, a, x0, y0, ansStr, r),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "potencial eletrostático com sinal",
				coordinates:    "coordenadas cartesianas 3D centradas em (x_0, y_0, 0)",
				modelValidity:  "potencial harmônico em esfera livre de cargas",
				limitingCase:   "independente do raio R da esfera desde que a esfera permaneça livre de cargas",
			},
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "V0": strconv.Itoa(v0), "R_m": strconv.Itoa(r), "x0": strconv.Itoa(x0), "y0": strconv.Itoa(y0)},
		)
	case 2:
		aCm := randRange(10, 32)
		bCm := randRange(aCm+15, 95)
		rCm := randRange(aCm+2, bCm-2)
		vB := randRange(0, 60)
		vA := vB + randRange(30, 200)
		a, b, r := float64(aCm), float64(bCm), float64(rCm)
		vr := (b*float64(vB)-a*float64(vA))/(b-a) + (a*b*float64(vA-vB))/((b-a)*r)
		ansStr := fmt2(vr)
		return makeProblem("estat_uniq_concentric", kp,
			fmt.Sprintf(`Duas cascas esféricas condutoras concêntricas de raios $a = %d\text{ cm}$ (a %d V) e $b = %d\text{ cm}$ (a %d V) envolvem uma lacuna de vácuo livre de cargas. Pela unicidade de Dirichlet, calcule o potencial exato no raio $r = %d\text{ cm}$ em volts. Arredonde para 2 casas decimais.`, aCm, vA, bCm, vB, rCm),
			ansStr,
			fmt.Sprintf(`Ajustando a forma harmônica esférica única $V(r) = A + B/r$ a $V(%d) = %d$ V e $V(%d) = %d$ V obtém-se $V(%d) = %s$ V.`, aCm, vA, bCm, vB, rCm, ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "tensões de contorno de Dirichlet fixadas nas cascas interna e externa",
				coordinates:    "coordenada radial esférica r em (a, b)",
				modelValidity:  "cavidade anular esférica livre de cargas (primeiro teorema de unicidade)",
				limitingCase:   "V(r) -> V_a quando r -> a; V(r) -> V_b quando r -> b",
			},
			map[string]string{"a_cm": strconv.Itoa(aCm), "VA_V": strconv.Itoa(vA), "b_cm": strconv.Itoa(bCm), "VB_V": strconv.Itoa(vB), "r_cm": strconv.Itoa(rCm)},
		)
	default:
		q1 := randRange(10, 90)
		q2 := randRange(-35, 80)
		if q1+q2 == 0 {
			q1 += 8
		}
		area := randRange(2, 35)
		avgDn := -(float64(q1+q2) * 1e-9) / (constEps0 * float64(area))
		ansStr := fmt2(avgDn)
		return makeProblem("estat_uniq_neumann_flux", kp,
			fmt.Sprintf(`Uma fronteira fechada de área superficial total %d $\text{m}^2$ no vácuo envolve dois condutores com cargas $Q_1 = %d\text{ nC}$ e $Q_2 = %d\text{ nC}$. Usando $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$ e a consistência de fluxo de Neumann $\oint (\partial V/\partial n)\,dA = -Q_{\text{enc}}/\varepsilon_0$, encontre a derivada normal externa média na superfície $\langle \partial V/\partial n \rangle$ em V/m. Arredonde para 2 casas decimais.`, area, q1, q2),
			ansStr,
			fmt.Sprintf(`A carga total envolvida é $Q_{\text{enc}} = %d$ nC. Dividindo $-Q_{\text{enc}}/(\varepsilon_0 A)$ obtém-se $\langle \partial V/\partial n \rangle = %s$ V/m.`, q1+q2, ansStr),
			physicsMeta{
				unit: "V/m", dimension: "M L T^-3 I^-1",
				signConvention: "a derivada normal externa dV/dn = -E_n é negativa para carga envolvida positiva",
				coordinates:    "superfície de fronteira fechada com vetor unitário normal externo",
				modelValidity:  "condição de consistência de contorno de Neumann (segundo teorema de unicidade)",
				limitingCase:   "a derivada normal média se anula quando Q_enc = 0",
			},
			map[string]string{"A_m2": strconv.Itoa(area), "Q1_nC": strconv.Itoa(q1), "Q2_nC": strconv.Itoa(q2)},
		)
	}
}

func genMethodOfImages(kp int) generator.Problem {
	switch kp {
	case 1:
		qUc := randRange(2, 65)
		dCm := randRange(10, 95)
		fN := 22.5 * float64(qUc*qUc) / float64(dCm*dCm)
		ansStr := fmt2(fN)
		return makeProblem("estat_img_plane_force", kp,
			fmt.Sprintf(`Uma carga puntiforme $q = %d\,\mu\text{C}$ é mantida %d cm acima de um plano condutor infinito aterrado no vácuo. Usando $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$, calcule o módulo da força eletrostática atrativa que puxa a carga em direção ao plano, em newtons. Arredonde para 2 casas decimais.`, qUc, dCm),
			ansStr,
			fmt.Sprintf(`Uma carga imagem $q' = -%d$ $\mu\text{C}$ a uma profundidade de %d cm abaixo do plano fica a uma distância $2d = %s$ m de $q$, resultando em $F = k_e q^2 / (4d^2) = %s$ N.`, qUc, dCm, fmt2(2.0*float64(dCm)/100.0), ansStr),
			physicsMeta{
				unit: "N", dimension: "M L T^-2",
				signConvention: "módulo da força atrativa dirigida em direção ao plano aterrado",
				coordinates:    "semiespaço z > 0 acima do plano aterrado z = 0",
				modelValidity:  "condutor aterrado ideal plano e infinito em eletrostática",
				limitingCase:   "F -> 0 quando d -> infinito; sempre atrativa independentemente do sinal de q",
			},
			map[string]string{"q_uC": strconv.Itoa(qUc), "d_cm": strconv.Itoa(dCm)},
		)
	case 2:
		qUc := randRange(5, 95)
		dCm := randRange(10, 60)
		rCm := randRange(1, 60)
		dM := float64(dCm) / 100.0
		rM := float64(rCm) / 100.0
		sigmaMag := float64(qUc) * dM / (2.0 * math.Pi * math.Pow(rM*rM+dM*dM, 1.5))
		ansStr := fmt2(sigmaMag)
		return makeProblem("estat_img_surface_sigma", kp,
			fmt.Sprintf(`Uma carga puntiforme $q = %d\,\mu\text{C}$ está %d cm diretamente acima de um plano condutor infinito aterrado. Calcule o módulo da densidade superficial de carga induzida $|\sigma(r)|$ no plano a uma distância radial $r = %d\text{ cm}$ do pé da perpendicular, em $\mu\text{C/m}^2$. Arredonde para 2 casas decimais.`, qUc, dCm, rCm),
			ansStr,
			fmt.Sprintf(`Pelo método das imagens, $|\sigma(r)| = q d / (2\pi (r^2 + d^2)^{3/2})$. Substituindo $q = %d$ $\mu\text{C}$, $d = %s$ m e $r = %s$ m, obtém-se %s $\mu\text{C/m}^2$.`, qUc, fmt2(dM), fmt2(rM), ansStr),
			physicsMeta{
				unit: "uC/m^2", dimension: "I T L^-2",
				signConvention: "módulo da densidade superficial de carga induzida (o sinal real é oposto ao de q)",
				coordinates:    "raio cilíndrico r no plano z = 0 sob a carga em (0, 0, d)",
				modelValidity:  "plano condutor infinito aterrado no vácuo",
				limitingCase:   "atinge o máximo em r = 0 como q/(2 pi d^2); decai como 1/r^3 para r >> d",
			},
			map[string]string{"q_uC": strconv.Itoa(qUc), "d_cm": strconv.Itoa(dCm), "r_cm": strconv.Itoa(rCm)},
		)
	default:
		rCm := randRange(10, 50)
		aCm := randRange(rCm+8, 120)
		qUc := randRange(4, 95)
		qPrime := -float64(qUc*rCm) / float64(aCm)
		ansStr := fmt2(qPrime)
		return makeProblem("estat_img_sphere", kp,
			fmt.Sprintf(`Uma carga puntiforme $q = %d\,\mu\text{C}$ está a uma distância $a = %d\text{ cm}$ do centro de uma esfera condutora aterrada de raio $R = %d\text{ cm}$. Calcule a carga imagem com sinal $q'$ colocada dentro da esfera, em $\mu\text{C}$. Arredonde para 2 casas decimais.`, qUc, aCm, rCm),
			ansStr,
			fmt.Sprintf(`Para manter $V = 0$ na superfície esférica, a carga imagem é $q' = -(R/a)q = -(%d/%d)(%d) = %s$ $\mu\text{C}$ no raio $b = R^2/a$.`, rCm, aCm, qUc, ansStr),
			physicsMeta{
				unit: "uC", dimension: "I T",
				signConvention: "a carga imagem tem sinal oposto ao da carga externa q",
				coordinates:    "linha radial do centro da esfera em direção à carga externa (a > R)",
				modelValidity:  "esfera condutora aterrada no vácuo (válido apenas para r >= R)",
				limitingCase:   "q' -> -q quando R -> infinito com d = a - R fixo (limite do plano)",
			},
			map[string]string{"q_uC": strconv.Itoa(qUc), "a_cm": strconv.Itoa(aCm), "R_cm": strconv.Itoa(rCm)},
		)
	}
}

func genMultipoleExpansion(kp int) generator.Problem {
	switch kp {
	case 1:
		qNc := randRange(3, 55)
		dMm := randRange(2, 25)
		rCm := randRange(25, 95)
		theta := randRange(15, 75)
		v := 90.0 * float64(qNc*dMm) * math.Cos(deg2rad(float64(theta))) / float64(rCm*rCm)
		ansStr := fmt2(v)
		return makeProblem("estat_dipole_potential", kp,
			fmt.Sprintf(`Um dipolo elétrico é formado por cargas $\pm %d\text{ nC}$ separadas por %d mm. Usando $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$ e a aproximação de dipolo de campo distante, calcule o potencial elétrico a uma distância de %d cm e ângulo polar de %d graus em relação ao eixo do dipolo, em volts. Arredonde para 2 casas decimais.`, qNc, dMm, rCm, theta),
			ansStr,
			fmt.Sprintf(`O momento de dipolo é $p = q d = (%d \times 10^{-9}\text{ C})(%d \times 10^{-3}\text{ m})$. Calculando $V = k_e p \cos\theta / r^2$ em $r = %s$ m e $\theta = %d^\circ$, obtém-se %s V.`, qNc, dMm, fmt2(float64(rCm)/100.0), theta, ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "p aponta de -q para +q; o potencial é positivo para 0 <= theta < 90 graus",
				coordinates:    "coordenadas esféricas (r, theta) medidas a partir do vetor de dipolo p",
				modelValidity:  "regime de multipolo de campo distante r >> d",
				limitingCase:   "V = 0 no plano equatorial theta = 90 graus; decai como 1/r^2",
			},
			map[string]string{"q_nC": strconv.Itoa(qNc), "d_mm": strconv.Itoa(dMm), "r_cm": strconv.Itoa(rCm), "theta_deg": strconv.Itoa(theta)},
		)
	case 2:
		pNcm := randRange(5, 130)
		rCm := randRange(25, 95)
		rM := float64(rCm) / 100.0
		eAx := 2.0 * constKe * (float64(pNcm) * 1e-9) / (rM * rM * rM)
		ansStr := fmt2(eAx)
		return makeProblem("estat_dipole_field", kp,
			fmt.Sprintf(`Um dipolo elétrico ideal de momento $p = %d\text{ nC}\cdot\text{m}$ está na origem no vácuo. Usando $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$, calcule o módulo do campo elétrico no eixo do dipolo a uma distância de %d cm, em V/m. Arredonde para 2 casas decimais.`, pNcm, rCm),
			ansStr,
			fmt.Sprintf(`No eixo do dipolo ($\theta = 0$), $E_{\text{axial}} = 2 k_e p / r^3 = 2(9 \times 10^9)(%d \times 10^{-9}) / (%s)^3 = %s$ V/m.`, pNcm, fmt2(rM), ansStr),
			physicsMeta{
				unit: "V/m", dimension: "M L T^-3 I^-1",
				signConvention: "o campo axial do dipolo aponta paralelamente a p",
				coordinates:    "distância axial r ao longo do eixo do dipolo (theta = 0)",
				modelValidity:  "dipolo puntiforme ideal no vácuo (r >> d)",
				limitingCase:   "o dobro do campo equatorial a igual distância; decai como 1/r^3",
			},
			map[string]string{"p_nCm": strconv.Itoa(pNcm), "r_cm": strconv.Itoa(rCm)},
		)
	default:
		pNcm := randRange(5, 95)
		eKvm := randRange(10, 95)
		theta := randRange(15, 75)
		tau := float64(pNcm*eKvm) * math.Sin(deg2rad(float64(theta)))
		ansStr := fmt2(tau)
		return makeProblem("estat_dipole_torque", kp,
			fmt.Sprintf(`Um dipolo elétrico de momento $p = %d\text{ nC}\cdot\text{m}$ é colocado em um campo elétrico uniforme de módulo %d kV/m formando um ângulo de %d graus com o campo. Calcule o módulo do torque que atua sobre o dipolo, em $\mu\text{N}\cdot\text{m}$. Arredonde para 2 casas decimais.`, pNcm, eKvm, theta),
			ansStr,
			fmt.Sprintf(`Aplicando $\tau = p E \sin\theta = (%d \times 10^{-9}\text{ C}\cdot\text{m})(%d \times 10^3\text{ V/m})\sin(%d^\circ)$, obtém-se %s $\mu\text{N}\cdot\text{m}$.`, pNcm, eKvm, theta, ansStr),
			physicsMeta{
				unit: "uN m", dimension: "M L^2 T^-2",
				signConvention: "o torque restaurador tau = p x E alinha p com E",
				coordinates:    "ângulo teta entre o momento de dipolo p e o campo uniforme E",
				modelValidity:  "dipolo rígido em campo elétrico externo uniforme (força resultante nula)",
				limitingCase:   "tau = 0 em teta = 0 ou 180 graus; máximo em teta = 90 graus",
			},
			map[string]string{"p_nCm": strconv.Itoa(pNcm), "E_kVm": strconv.Itoa(eKvm), "theta_deg": strconv.Itoa(theta)},
		)
	}
}
