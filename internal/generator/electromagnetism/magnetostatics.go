package electromagnetism

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func magnetostaticsConcepts() []emGen {
	return []emGen{
		{id: "em.mag.lorentz_force", label: "Força magnética de Lorentz e movimento ciclotrônico", gen: genLorentzForce},
		{id: "em.mag.force_on_currents", label: "Força e torque magnéticos em espiras de corrente", gen: genForceOnCurrents},
		{id: "em.mag.biot_savart", label: "Lei de Biot-Savart para correntes estacionárias", gen: genBiotSavart},
		{id: "em.mag.ampere_law", label: "Lei circuital de Ampère e rotacional magnetostático", gen: genAmpereLaw},
		{id: "em.mag.vector_potential", label: "Potencial vetor magnético e calibre de Coulomb", gen: genVectorPotential},
		{id: "em.mag.magnetic_dipoles", label: "Momentos de dipolo magnético e campos distantes", gen: genMagneticDipoles},
		{id: "em.mag.magnetization_bound", label: "Magnetização e correntes ligadas", gen: genMagnetizationBound},
		{id: "em.mag.auxiliary_field_h", label: "Campo magnético auxiliar H e meios lineares", gen: genAuxiliaryFieldH},
		{id: "em.mag.magnetic_boundary", label: "Condições de contorno magnetostáticas entre meios", gen: genMagneticBoundary},
		{id: "em.mag.ferromagnetism", label: "Paramagnetismo, diamagnetismo e ferromagnetismo", gen: genFerromagnetism},
	}
}

func genLorentzForce(kp int) generator.Problem {
	switch kp {
	case 1:
		qUc := randRange(2, 45)
		vKms := randRange(5, 85)  // km/s = 1e3 m/s
		bMt := randRange(20, 450) // mT = 1e-3 T
		theta := randRange(15, 85)
		// F in mN = (qUc*1e-6)*(vKms*1e3)*(bMt*1e-3)*sin(theta)*1e3 = qUc * vKms * bMt * 1e-3 * sin(theta)
		fMn := float64(qUc*vKms*bMt) * 1e-3 * math.Sin(deg2rad(float64(theta)))
		ansStr := fmt2(fMn)
		return makeProblem("mag_lorentz_force", kp,
			fmt.Sprintf(`Uma partícula de carga $q = %d\,\mu\text{C}$ se move a %d km/s através de um campo magnético uniforme de módulo %d mT formando um ângulo de %d graus com o campo. Calcule o módulo da força magnética de Lorentz sobre a partícula em milinewtons (mN). Arredonde para 2 casas decimais.`, qUc, vKms, bMt, theta),
			ansStr,
			fmt.Sprintf(`Usando $F_B = |q| v B \sin\theta = (%d \times 10^{-6}\text{ C})(%d \times 10^3\text{ m/s})(%d \times 10^{-3}\text{ T})\sin(%d^\circ)$ obtém-se $F_B = %s$ mN.`, qUc, vKms, bMt, theta, ansStr),
			physicsMeta{
				unit: "mN", dimension: "M L T^-2",
				signConvention: "módulo de q(v x B) usando a regra da mão direita",
				coordinates:    "ângulo teta entre a velocidade v e o campo uniforme B",
				modelValidity:  "carga puntiforme em movimento num campo magnético uniforme (trabalho nulo)",
				limitingCase:   "F_B = 0 para movimento paralelo teta = 0; máximo em teta = 90 graus",
			},
			map[string]string{"q_uC": strconv.Itoa(qUc), "v_kms": strconv.Itoa(vKms), "B_mT": strconv.Itoa(bMt), "theta_deg": strconv.Itoa(theta)},
		)
	case 2:
		// Ion mass m in 1e-26 kg (e.g. 2 to 45), q = k * 1.6e-19 C (k in 1..4), v in 10^5 m/s (2..25), B in mT (50..900)
		// r = (m*1e-26)*(v*1e5) / (qMul*1.6e-19 * B*1e-3) = (m * v) / (qMul * 1.6 * B) * 10 m -> in cm: * 1000
		m26 := randRange(2, 48)
		v5 := randRange(2, 30)
		bMt := randRange(80, 950)
		rCm := (float64(m26) * 1e-26) * (float64(v5) * 1e5) / (1.6e-19 * (float64(bMt) * 1e-3)) * 100.0
		ansStr := fmt2(rCm)
		return makeProblem("mag_lorentz_cyclotron", kp,
			fmt.Sprintf(`Um íon com carga única ($q = 1.6 \times 10^{-19}\text{ C}$) de massa $%d \times 10^{-26}\text{ kg}$ entra perpendicularmente num campo magnético uniforme de %d mT com velocidade $%d \times 10^5\text{ m/s}$. Calcule o raio da órbita circular ciclotrônica em centímetros (cm). Arredonde para 2 casas decimais.`, m26, bMt, v5),
			ansStr,
			fmt.Sprintf(`Igualando $|q|vB = mv^2/r$ obtém-se $r = mv/(|q|B) = (%d \times 10^{-26})(%d \times 10^5) / ((1.6 \times 10^{-19})(%d \times 10^{-3})) = %s$ cm.`, m26, v5, bMt, ansStr),
			physicsMeta{
				unit: "cm", dimension: "L",
				signConvention: "raio de órbita positivo para injeção perpendicular",
				coordinates:    "órbita circular no plano perpendicular ao campo B uniforme",
				modelValidity:  "movimento ciclotrônico não relativístico (v << c)",
				limitingCase:   "r cresce linearmente com o momento mv e diminui inversamente com B",
			},
			map[string]string{"m_1e26kg": strconv.Itoa(m26), "B_mT": strconv.Itoa(bMt), "v_1e5ms": strconv.Itoa(v5)},
		)
	default:
		eKvm := randRange(12, 180)
		bMt := randRange(15, 250)
		// v = (eKvm * 1e3) / (bMt * 1e-3) = (eKvm/bMt) * 1e6 m/s -> in km/s: (eKvm/bMt) * 1000
		vKms := (float64(eKvm) * 1e3) / (float64(bMt) * 1e-3) / 1000.0
		ansStr := fmt2(vKms)
		return makeProblem("mag_lorentz_selector", kp,
			fmt.Sprintf(`Um seletor de velocidades de campos cruzados aplica um campo elétrico uniforme de %d kV/m perpendicular a um campo magnético uniforme de %d mT. Calcule a velocidade de partículas carregadas não desviadas que passam em linha reta pelo seletor em km/s. Arredonde para 2 casas decimais.`, eKvm, bMt),
			ansStr,
			fmt.Sprintf(`Força de Lorentz resultante nula exige $qE = qvB$, resultando em $v = E/B = (%d \times 10^3\text{ V/m}) / (%d \times 10^{-3}\text{ T}) = %s$ km/s, independente de $q$ e $m$.`, eKvm, bMt, ansStr),
			physicsMeta{
				unit: "km/s", dimension: "L T^-1",
				signConvention: "velocidade selecionada ao longo da direção E x B",
				coordinates:    "E, B e velocidade do feixe v mutuamente ortogonais",
				modelValidity:  "campos uniformes cruzados com v = E/B < c",
				limitingCase:   "independente do sinal da carga ou da massa da partícula",
			},
			map[string]string{"E_kVm": strconv.Itoa(eKvm), "B_mT": strconv.Itoa(bMt)},
		)
	}
}

func genForceOnCurrents(kp int) generator.Problem {
	switch kp {
	case 1:
		curr := randRange(2, 40)
		lenCm := randRange(15, 95)
		bMt := randRange(25, 450)
		theta := randRange(15, 85)
		// F in mN = curr * (lenCm/100) * (bMt/1000) * sin * 1000 = curr * lenCm * bMt / 100 * sin
		fMn := float64(curr) * (float64(lenCm) / 100.0) * float64(bMt) * math.Sin(deg2rad(float64(theta)))
		ansStr := fmt2(fMn)
		return makeProblem("mag_curr_wire_force", kp,
			fmt.Sprintf(`Um fio rígido reto de comprimento %d cm conduz corrente estacionária de %d A através de um campo magnético uniforme de %d mT formando um ângulo de %d graus com as linhas de campo. Calcule o módulo da força magnética sobre o fio em milinewtons (mN). Arredonde para 2 casas decimais.`, lenCm, curr, bMt, theta),
			ansStr,
			fmt.Sprintf(`Aplicando $F = I L B \sin\theta = (%d\text{ A})(%s\text{ m})(%d \times 10^{-3}\text{ T})\sin(%d^\circ)$ obtém-se $F = %s$ mN.`, curr, fmt2(float64(lenCm)/100.0), bMt, theta, ansStr),
			physicsMeta{
				unit: "mN", dimension: "M L T^-2",
				signConvention: "a direção da força segue a regra da mão direita I(L x B)",
				coordinates:    "segmento de fio reto formando ângulo teta com o campo B uniforme",
				modelValidity:  "corrente estacionária em um campo magnético uniforme",
				limitingCase:   "F = 0 quando o fio é paralelo a B; F = I L B quando perpendicular",
			},
			map[string]string{"L_cm": strconv.Itoa(lenCm), "I_A": strconv.Itoa(curr), "B_mT": strconv.Itoa(bMt), "theta_deg": strconv.Itoa(theta)},
		)
	case 2:
		turns := randRange(10, 80)
		curr := randRange(2, 25)
		areaCm2 := randRange(20, 250)
		bMt := randRange(40, 500)
		theta := randRange(15, 85)
		// tau in mN*m = turns * curr * (areaCm2*1e-4) * (bMt*1e-3) * sin * 1e3 = turns * curr * areaCm2 * bMt * 1e-4 * sin
		tauMnm := float64(turns*curr*areaCm2*bMt) * 1e-4 * math.Sin(deg2rad(float64(theta)))
		ansStr := fmt2(tauMnm)
		return makeProblem("mag_curr_loop_torque", kp,
			fmt.Sprintf(`Uma bobina plana de %d espiras e área %d $\text{cm}^2$ conduz uma corrente estacionária de %d A em um campo magnético uniforme de %d mT. A normal à área da bobina forma um ângulo de %d graus com o campo. Calcule o módulo do torque magnético sobre a bobina em $\text{mN}\cdot\text{m}$. Arredonde para 2 casas decimais.`, turns, areaCm2, curr, bMt, theta),
			ansStr,
			fmt.Sprintf(`O torque magnético é $\tau = N I A B \sin\theta = (%d)(%d\text{ A})(%d \times 10^{-4}\text{ m}^2)(%d \times 10^{-3}\text{ T})\sin(%d^\circ) = %s$ $\text{mN}\cdot\text{m}$.`, turns, curr, areaCm2, bMt, theta, ansStr),
			physicsMeta{
				unit: "mN m", dimension: "M L^2 T^-2",
				signConvention: "torque tau = mu x B gira a normal n-hat em direção a B",
				coordinates:    "ângulo theta entre a normal à área da espira e o campo uniforme B",
				modelValidity:  "bobina de corrente plana rígida em campo magnético uniforme",
				limitingCase:   "tau = 0 quando a normal se alinha com B; máximo quando o plano da espira é paralelo a B",
			},
			map[string]string{"N": strconv.Itoa(turns), "A_cm2": strconv.Itoa(areaCm2), "I_A": strconv.Itoa(curr), "B_mT": strconv.Itoa(bMt), "theta_deg": strconv.Itoa(theta)},
		)
	default:
		i1 := randRange(4, 65)
		i2 := randRange(4, 65)
		dCm := randRange(2, 35)
		// F/L in uN/m = (mu0/(2*pi)) * i1 * i2 / (dCm*1e-2) * 1e6 = 2e-7 * i1 * i2 / dCm * 1e8 = 20 * i1 * i2 / dCm
		fPerL := 20.0 * float64(i1*i2) / float64(dCm)
		ansStr := fmt2(fPerL)
		return makeProblem("mag_curr_parallel_wires", kp,
			fmt.Sprintf(`Dois fios retos paralelos longos separados por %d cm conduzem correntes estacionárias $I_1 = %d\text{ A}$ e $I_2 = %d\text{ A}$ no mesmo sentido. Usando $\mu_0/(2\pi) = 2 \times 10^{-7}\text{ T}\cdot\text{m/A}$, calcule o módulo da força magnética atrativa por unidade de comprimento entre os fios em $\mu\text{N/m}$. Arredonde para 2 casas decimais.`, dCm, i1, i2),
			ansStr,
			fmt.Sprintf(`Aplicando $F/L = \mu_0 I_1 I_2 / (2\pi d) = (2 \times 10^{-7})(%d)(%d) / (%s\text{ m})$ obtém-se %s $\mu\text{N/m}$.`, i1, i2, fmt2(float64(dCm)/100.0), ansStr),
			physicsMeta{
				unit: "uN/m", dimension: "M T^-2",
				signConvention: "atrativa para correntes paralelas; repulsiva para correntes antiparalelas",
				coordinates:    "separação perpendicular d entre fios paralelos infinitos",
				modelValidity:  "comprimento do fio L >> d com correntes estacionárias no vácuo",
				limitingCase:   "força por comprimento decai como 1/d",
			},
			map[string]string{"d_cm": strconv.Itoa(dCm), "I1_A": strconv.Itoa(i1), "I2_A": strconv.Itoa(i2)},
		)
	}
}

func genBiotSavart(kp int) generator.Problem {
	switch kp {
	case 1:
		curr := randRange(5, 140)
		rCm := randRange(2, 65)
		// B in uT = (2e-7 * curr / (rCm*1e-2)) * 1e6 = 20 * curr / rCm
		bUt := 20.0 * float64(curr) / float64(rCm)
		ansStr := fmt2(bUt)
		return makeProblem("mag_bs_straight_wire", kp,
			fmt.Sprintf(`Um fio reto muito longo conduz uma corrente estacionária de %d A no vácuo. Usando $\mu_0/(2\pi) = 2 \times 10^{-7}\text{ T}\cdot\text{m/A}$, calcule o módulo do campo magnético a uma distância perpendicular de %d cm do fio em microteslas ($\mu\text{T}$). Arredonde para 2 casas decimais.`, curr, rCm),
			ansStr,
			fmt.Sprintf(`Pela lei de Biot-Savart para um fio infinito, $B = \mu_0 I / (2\pi r) = (2 \times 10^{-7})(%d) / (%s\text{ m}) = %s$ $\mu\text{T}$.`, curr, fmt2(float64(rCm)/100.0), ansStr),
			physicsMeta{
				unit: "uT", dimension: "M T^-2 I^-1",
				signConvention: "direção azimutal do campo dada pela regra da mão direita em torno da corrente",
				coordinates:    "distância radial cilíndrica r do eixo do fio",
				modelValidity:  "fio reto longo com corrente estacionária no vácuo (L >> r)",
				limitingCase:   "B decai como 1/r quando r -> infinito",
			},
			map[string]string{"I_A": strconv.Itoa(curr), "r_cm": strconv.Itoa(rCm)},
		)
	case 2:
		curr := randRange(4, 60)
		rCm := randRange(5, 50)
		phiDeg := randRange(30, 330)
		// B in uT = (mu0 * I * phi_rad) / (4*pi*R) * 1e6 = 1e-7 * I * phi_rad / (rCm*1e-2) * 1e6 = 10 * I * phi_rad / rCm
		bUt := 10.0 * float64(curr) * deg2rad(float64(phiDeg)) / float64(rCm)
		ansStr := fmt2(bUt)
		return makeProblem("mag_bs_circular_arc", kp,
			fmt.Sprintf(`Um arco circular de fio de raio %d cm subentende um ângulo central de %d graus e conduz uma corrente estacionária de %d A (com terminais radiais retos apontando para fora do centro). Usando $\mu_0 = 4\pi \times 10^{-7}\text{ T}\cdot\text{m/A}$, calcule o módulo do campo magnético no centro de curvatura em $\mu\text{T}$. Arredonde para 2 casas decimais.`, rCm, phiDeg, curr),
			ansStr,
			fmt.Sprintf(`Os terminais radiais contribuem com campo nulo no centro. Convertendo %d graus para radianos e aplicando $B = \mu_0 I \phi / (4\pi R)$ com $R = %s$ m obtém-se $B = %s$ $\mu\text{T}$.`, phiDeg, fmt2(float64(rCm)/100.0), ansStr),
			physicsMeta{
				unit: "uT", dimension: "M T^-2 I^-1",
				signConvention: "campo perpendicular ao plano do arco pela regra da mão direita",
				coordinates:    "centro de curvatura do arco circular de raio R",
				modelValidity:  "arco de corrente filamentar estacionária no vácuo",
				limitingCase:   "reduz-se ao campo no centro da espira completa mu_0 I / (2R) em phi = 360 graus",
			},
			map[string]string{"R_cm": strconv.Itoa(rCm), "phi_deg": strconv.Itoa(phiDeg), "I_A": strconv.Itoa(curr)},
		)
	default:
		turns := randRange(4, 35)
		curr := randRange(2, 25)
		rCm := randRange(10, 55)
		zCm := randRange(5, 55)
		rM := float64(rCm) / 100.0
		zM := float64(zCm) / 100.0
		bUt := (float64(turns) * constMu0 * float64(curr) * rM * rM / (2.0 * math.Pow(zM*zM+rM*rM, 1.5))) * 1e6
		ansStr := fmt2(bUt)
		return makeProblem("mag_bs_loop_axis", kp,
			fmt.Sprintf(`Uma bobina circular de %d espiras firmemente enroladas e raio %d cm conduz uma corrente estacionária de %d A no vácuo. Usando $\mu_0 = 4\pi \times 10^{-7}\text{ T}\cdot\text{m/A}$, calcule o módulo do campo magnético axial a uma distância $z = %d\text{ cm}$ ao longo do eixo de simetria em $\mu\text{T}$. Arredonde para 2 casas decimais.`, turns, rCm, curr, zCm),
			ansStr,
			fmt.Sprintf(`Pela lei de Biot-Savart no eixo da espira, $B_z = N \mu_0 I R^2 / (2(z^2 + R^2)^{3/2})$. Substituindo $R = %s$ m e $z = %s$ m obtém-se $B_z = %s$ $\mu\text{T}$.`, fmt2(rM), fmt2(zM), ansStr),
			physicsMeta{
				unit: "uT", dimension: "M T^-2 I^-1",
				signConvention: "campo axial ao longo da normal da espira dado pela regra da mão direita",
				coordinates:    "eixo de simetria cilíndrica z perpendicular ao plano da bobina",
				modelValidity:  "bobina circular fina com corrente estacionária no vácuo",
				limitingCase:   "máximo em z = 0 como N mu_0 I/(2R); decai como dipolo 1/z^3 para z >> R",
			},
			map[string]string{"N": strconv.Itoa(turns), "R_cm": strconv.Itoa(rCm), "I_A": strconv.Itoa(curr), "z_cm": strconv.Itoa(zCm)},
		)
	}
}

func genAmpereLaw(kp int) generator.Problem {
	switch kp {
	case 1:
		i1 := randRange(8, 85)
		i2 := randRange(4, 75)
		i3 := randRange(5, 65)
		if i1 == i2 {
			i1 += 6
		}
		// circulation = mu0 * (i1 - i2) in uT*m = 0.4 * pi * (i1 - i2)
		circ := constMu0 * float64(i1-i2) * 1e6
		ansStr := fmt2(circ)
		return makeProblem("mag_amp_circulation", kp,
			fmt.Sprintf(`Uma curva amperiana fechada orientada envolve dois fios longos conduzindo correntes estacionárias $I_1 = %d\text{ A}$ no sentido positivo da regra da mão direita e $I_2 = %d\text{ A}$ no sentido oposto, enquanto um terceiro fio conduzindo $I_3 = %d\text{ A}$ está fora da curva. Usando $\mu_0 = 4\pi \times 10^{-7}\text{ T}\cdot\text{m/A}$, calcule a integral de linha fechada $\oint \mathbf{B}\cdot d\mathbf{l}$ em $\mu\text{T}\cdot\text{m}$. Arredonde para 2 casas decimais.`, i1, i2, i3),
			ansStr,
			fmt.Sprintf(`Apenas correntes enlaçadas contribuem: $I_{\text{enc}} = %d - %d = %d$ A. A lei de Ampère dá $\oint \mathbf{B}\cdot d\mathbf{l} = \mu_0 I_{\text{enc}} = %s$ $\mu\text{T}\cdot\text{m}$.`, i1, i2, i1-i2, ansStr),
			physicsMeta{
				unit: "uT m", dimension: "M L T^-2 I^-1",
				signConvention: "correntes que atravessam a superfície ao longo da normal da regra da mão direita são positivas",
				coordinates:    "contorno amperiano fechado e orientado no espaço 3D",
				modelValidity:  "correntes magnetostáticas estacionárias (div J = 0)",
				limitingCase:   "o fio externo I_3 contribui com circulação líquida nula",
			},
			map[string]string{"I1_A": strconv.Itoa(i1), "I2_A": strconv.Itoa(i2), "I3_A": strconv.Itoa(i3)},
		)
	case 2:
		rBigMm := randRange(12, 60)
		rSmallMm := randRange(2, rBigMm-2)
		curr := randRange(15, 160)
		// B in mT = mu0 * I * r / (2*pi*R^2) * 1e3 = 2e-7 * I * (r*1e-3) / (R*1e-3)^2 * 1e3 = 0.2 * I * r / R^2
		bMt := 0.2 * float64(curr*rSmallMm) / float64(rBigMm*rBigMm)
		ansStr := fmt2(bMt)
		return makeProblem("mag_amp_inside_wire", kp,
			fmt.Sprintf(`Um longo condutor cilíndrico maciço de raio %d mm transporta uma corrente estacionária uniforme de %d A. Usando $\mu_0/(2\pi) = 2 \times 10^{-7}\text{ T}\cdot\text{m/A}$, calcule o módulo do campo magnético no interior do fio a uma distância radial de %d mm do eixo, em militeslas (mT). Arredonde para 2 casas decimais.`, rBigMm, curr, rSmallMm),
			ansStr,
			fmt.Sprintf(`A corrente enlaçada é $I(r^2/R^2)$, então a lei de Ampère dá $B(r) = \mu_0 I r / (2\pi R^2) = (2 \times 10^{-7})(%d)(%d \times 10^{-3}) / (%d \times 10^{-3})^2 = %s$ mT.`, curr, rSmallMm, rBigMm, ansStr),
			physicsMeta{
				unit: "mT", dimension: "M T^-2 I^-1",
				signConvention: "campo azimutal seguindo a regra da mão direita com a corrente",
				coordinates:    "coordenada radial cilíndrica r < R no interior do fio",
				modelValidity:  "densidade de corrente estacionária uniforme em condutor cilíndrico longo",
				limitingCase:   "B(0) = 0 no eixo; coincide com o campo exterior em r = R",
			},
			map[string]string{"R_mm": strconv.Itoa(rBigMm), "I_A": strconv.Itoa(curr), "r_mm": strconv.Itoa(rSmallMm)},
		)
	default:
		turns := randRange(150, 950)
		lenCm := randRange(15, 85)
		curr := randRange(2, 30)
		// B in mT = mu0 * (turns / (lenCm/100)) * curr * 1e3
		bMt := constMu0 * (float64(turns) / (float64(lenCm) / 100.0)) * float64(curr) * 1e3
		ansStr := fmt2(bMt)
		return makeProblem("mag_amp_solenoid", kp,
			fmt.Sprintf(`Um longo solenoide de núcleo de ar de comprimento %d cm tem %d espiras uniformemente enroladas e transporta uma corrente estacionária de %d A. Usando $\mu_0 = 4\pi \times 10^{-7}\text{ T}\cdot\text{m/A}$, calcule o módulo do campo magnético axial uniforme no interior, em militeslas (mT). Arredonde para 2 casas decimais.`, lenCm, turns, curr),
			ansStr,
			fmt.Sprintf(`A densidade de espiras é $n = N/L = %d / %s$ $\text{m}^{-1}$. A lei de Ampère dá $B = \mu_0 n I = %s$ mT.`, turns, fmt2(float64(lenCm)/100.0), ansStr),
			physicsMeta{
				unit: "mT", dimension: "M T^-2 I^-1",
				signConvention: "campo axial uniforme orientado pela regra da mão direita em torno das espiras",
				coordinates:    "eixo interior de um solenoide longo (L >> R)",
				modelValidity:  "solenoide longo ideal com campo exterior desprezível",
				limitingCase:   "o campo cai para metade (1/2) mu_0 n I nas extremidades abertas",
			},
			map[string]string{"L_cm": strconv.Itoa(lenCm), "N": strconv.Itoa(turns), "I_A": strconv.Itoa(curr)},
		)
	}
}

func genVectorPotential(kp int) generator.Problem {
	switch kp {
	case 1:
		ax := randNonZero(-20, 20)
		ay := randNonZero(-20, 20)
		bx := randRange(2, 20)
		by := randRange(2, 20)
		x0 := randRange(1, 8)
		y0 := randRange(1, 8)
		// A = (ax * y^2) x-hat + (ay * x^2 + bx * y) y-hat  -> B_z = dA_y/dx - dA_x/dy = 2*ay*x0 - 2*ax*y0
		bz := 2*ay*x0 - 2*ax*y0
		if bz == 0 {
			ay += 3
			bz = 2*ay*x0 - 2*ax*y0
		}
		ansStr := strconv.Itoa(bz)
		return makeProblem("mag_vecpot_curl", kp,
			fmt.Sprintf(`Um potencial vetor magnético em $\text{mT}\cdot\text{m}$ é dado por $\mathbf{A}(x, y) = (%d y^2 + %d x)\,\hat{\mathbf{x}} + (%d x^2 + %d y)\,\hat{\mathbf{y}}$ (coordenadas em metros). Calcule a componente do campo magnético $B_z = (\nabla \times \mathbf{A})_z$ em $(%d\text{ m}, %d\text{ m})$ em militeslas (mT). (insira um número exato)`, ax, bx, ay, by, x0, y0),
			ansStr,
			fmt.Sprintf(`Avaliando $B_z = \partial A_y/\partial x - \partial A_x/\partial y = 2(%d)x - 2(%d)y$ em $(%d, %d)$ obtém-se $B_z = %s$ mT.`, ay, ax, x0, y0, ansStr),
			physicsMeta{
				unit: "mT", dimension: "M T^-2 I^-1",
				signConvention: "rotacional cartesiano destro B_z = dA_y/dx - dA_x/dy",
				coordinates:    "plano cartesiano xy 2D em metros",
				modelValidity:  "potencial vetor magnético suave com div B = 0 identicamente",
				limitingCase:   "termos puramente longitudinais bx*x x-hat e by*y y-hat têm rotacional nulo",
			},
			map[string]string{"ax": strconv.Itoa(ax), "bx": strconv.Itoa(bx), "ay": strconv.Itoa(ay), "by": strconv.Itoa(by), "x0": strconv.Itoa(x0), "y0": strconv.Itoa(y0)},
		)
	case 2:
		rCm := randRange(8, 85)
		aPhi := randRange(5, 140) // mT*m
		// Phi_B = oint A dot dl = aPhi * 2*pi*(rCm/100) in mWb
		phiMwb := float64(aPhi) * 2.0 * math.Pi * (float64(rCm) / 100.0)
		ansStr := fmt2(phiMwb)
		return makeProblem("mag_vecpot_stokes_flux", kp,
			fmt.Sprintf(`Em torno de uma espira circular de raio %d cm centrada em um longo solenoide, o potencial vetor magnético azimutal tem módulo constante $A_\phi = %d\text{ mT}\cdot\text{m}$. Usando o teorema de Stokes $\Phi_B = \oint \mathbf{A}\cdot d\mathbf{l}$, calcule o fluxo magnético enlaçado pela espira em miliwebers (mWb). Arredonde para 2 casas decimais.`, rCm, aPhi),
			ansStr,
			fmt.Sprintf(`Integrando a constante $A_\phi$ ao longo da circunferência $2\pi r$ com $r = %s$ m obtém-se $\Phi_B = 2\pi r A_\phi = %s$ mWb.`, fmt2(float64(rCm)/100.0), ansStr),
			physicsMeta{
				unit: "mWb", dimension: "M L^2 T^-2 I^-1",
				signConvention: "fluxo positivo associado a A_phi anti-horário pela regra da mão direita",
				coordinates:    "contorno circular de raio r centrado no eixo do solenoide",
				modelValidity:  "o teorema de Stokes vale mesmo onde B = 0 fora do solenoide",
				limitingCase:   "A_phi decai como 1/r fora do solenoide, então 2 pi r A_phi permanece constante",
			},
			map[string]string{"r_cm": strconv.Itoa(rCm), "Aphi_mTm": strconv.Itoa(aPhi)},
		)
	default:
		bMt := randRange(12, 240)
		rCm := randRange(5, 95)
		// Symmetric Coulomb gauge A = (1/2) B x r -> A_phi = (1/2) B r in mT*m = 0.5 * bMt * (rCm/100)
		aPhi := 0.5 * float64(bMt) * (float64(rCm) / 100.0)
		ansStr := fmt2(aPhi)
		return makeProblem("mag_vecpot_uniform_gauge", kp,
			fmt.Sprintf(`Um campo magnético uniforme $\mathbf{B} = %d\hat{\mathbf{z}}\text{ mT}$ é representado no gauge de Coulomb simétrico $\mathbf{A} = \frac{1}{2}(\mathbf{B}\times\mathbf{r})$ satisfazendo $\nabla\cdot\mathbf{A} = 0$. Calcule o módulo de $\mathbf{A}$ no raio cilíndrico $r = %d\text{ cm}$ em $\text{mT}\cdot\text{m}$. Arredonde para 2 casas decimais.`, bMt, rCm),
			ansStr,
			fmt.Sprintf(`No gauge de Coulomb simétrico, $|\mathbf{A}| = \frac{1}{2} B r = 0.5(%d\text{ mT})(%s\text{ m}) = %s$ $\text{mT}\cdot\text{m}$.`, bMt, fmt2(float64(rCm)/100.0), ansStr),
			physicsMeta{
				unit: "mT m", dimension: "M L T^-2 I^-1",
				signConvention: "potencial vetor azimutal ao longo de +phi-hat para B ao longo de +z",
				coordinates:    "raio cilíndrico r perpendicular ao campo uniforme B",
				modelValidity:  "representação simétrica no gauge de Coulomb de um B estático uniforme",
				limitingCase:   "A se anula no eixo z (r = 0) e satisfaz div A = 0 em todos os pontos",
			},
			map[string]string{"B_mT": strconv.Itoa(bMt), "r_cm": strconv.Itoa(rCm)},
		)
	}
}

func genMagneticDipoles(kp int) generator.Problem {
	switch kp {
	case 1:
		turns := randRange(5, 95)
		curr := randRange(2, 40)
		rCm := randRange(3, 35)
		rM := float64(rCm) / 100.0
		mVal := float64(turns*curr) * math.Pi * rM * rM
		ansStr := fmt2(mVal)
		return makeProblem("mag_dip_moment", kp,
			fmt.Sprintf(`Uma bobina circular de %d espiras e raio %d cm conduz uma corrente estacionária de %d A. Calcule o módulo do seu momento de dipolo magnético $m$ em $\text{A}\cdot\text{m}^2$. Arredonde para 2 casas decimais.`, turns, rCm, curr),
			ansStr,
			fmt.Sprintf(`A área da espira é $A = \pi R^2 = \pi(%s\text{ m})^2$, logo $m = N I A = (%d)(%d)\pi(%s)^2 = %s$ $\text{A}\cdot\text{m}^2$.`, fmt2(rM), turns, curr, fmt2(rM), ansStr),
			physicsMeta{
				unit: "A m^2", dimension: "I L^2",
				signConvention: "m aponta ao longo da normal pela regra da mão direita em relação à circulação da corrente",
				coordinates:    "bobina circular plana de raio R",
				modelValidity:  "espira de corrente filamentar estacionária",
				limitingCase:   "m escala quadraticamente com o raio R",
			},
			map[string]string{"N": strconv.Itoa(turns), "R_cm": strconv.Itoa(rCm), "I_A": strconv.Itoa(curr)},
		)
	case 2:
		m10 := randRange(12, 180) // m = m10/10 A*m^2 (1.2 to 18.0)
		mVal := float64(m10) / 10.0
		rCm := randRange(25, 95)
		rM := float64(rCm) / 100.0
		// B_axial in uT = (mu0/(4pi)) * 2*m / r^3 * 1e6 = 1e-7 * 2*m / r^3 * 1e6 = 0.2 * m / r^3
		bUt := 0.2 * mVal / (rM * rM * rM)
		ansStr := fmt2(bUt)
		return makeProblem("mag_dip_far_field", kp,
			fmt.Sprintf(`Um pequeno dipolo magnético de momento $m = %s\text{ A}\cdot\text{m}^2$ está na origem no vácuo. Usando $\mu_0/(4\pi) = 10^{-7}\text{ T}\cdot\text{m/A}$, calcule o módulo do campo magnético distante no eixo a uma distância de %d cm em $\mu\text{T}$. Arredonde para 2 casas decimais.`, fmt1(mVal), rCm),
			ansStr,
			fmt.Sprintf(`No eixo do dipolo ($\theta = 0$), $B_{\text{axial}} = (\mu_0/4\pi)(2m/r^3) = 10^{-7}(2 \times %s) / (%s)^3 = %s$ $\mu\text{T}$.`, fmt1(mVal), fmt2(rM), ansStr),
			physicsMeta{
				unit: "uT", dimension: "M T^-2 I^-1",
				signConvention: "o campo axial aponta paralelamente ao momento de dipolo m",
				coordinates:    "distância axial r >> raio da espira",
				modelValidity:  "aproximação de dipolo magnético de campo distante no vácuo",
				limitingCase:   "o dobro do campo equatorial a igual distância; decai como 1/r^3",
			},
			map[string]string{"m_Am2": fmt1(mVal), "r_cm": strconv.Itoa(rCm)},
		)
	default:
		m10 := randRange(10, 150) // 1.0 to 15.0 A*m^2
		mVal := float64(m10) / 10.0
		bMt := randRange(25, 600)
		th1 := randRange(0, 60)
		th2 := randRange(th1+25, 180)
		// W in mJ = U(th2) - U(th1) = m * (bMt*1e-3) * (cos(th1) - cos(th2)) * 1e3 = m * bMt * (cos(th1) - cos(th2))
		workMj := mVal * float64(bMt) * (math.Cos(deg2rad(float64(th1))) - math.Cos(deg2rad(float64(th2))))
		ansStr := fmt2(workMj)
		return makeProblem("mag_dip_work", kp,
			fmt.Sprintf(`Um dipolo magnético de momento $m = %s\text{ A}\cdot\text{m}^2$ está em um campo magnético uniforme de %d mT. Calcule o trabalho externo necessário para girar o dipolo do ângulo %d graus para o ângulo %d graus em relação a $\mathbf{B}$ em milijoules (mJ). Arredonde para 2 casas decimais.`, fmt1(mVal), bMt, th1, th2),
			ansStr,
			fmt.Sprintf(`De $U(\theta) = -m B \cos\theta$, o trabalho externo é $W = U(%d^\circ) - U(%d^\circ) = m B (\cos %d^\circ - \cos %d^\circ) = %s$ mJ.`, th2, th1, th1, th2, ansStr),
			physicsMeta{
				unit: "mJ", dimension: "M L^2 T^-2",
				signConvention: "trabalho externo positivo gira o dipolo para longe do alinhamento com B",
				coordinates:    "ângulo polar theta entre m e o campo B uniforme",
				modelValidity:  "dipolo magnético rígido em campo magnético estático uniforme",
				limitingCase:   "inversão completa do spin de 0 a 180 graus requer W = 2 m B",
			},
			map[string]string{"m_Am2": fmt1(mVal), "B_mT": strconv.Itoa(bMt), "theta1_deg": strconv.Itoa(th1), "theta2_deg": strconv.Itoa(th2)},
		)
	}
}

func genMagnetizationBound(kp int) generator.Problem {
	switch kp {
	case 1:
		mKam := randRange(10, 180) // kA/m
		theta := randRange(15, 85)
		kb := float64(mKam) * math.Sin(deg2rad(float64(theta)))
		ansStr := fmt2(kb)
		return makeProblem("mag_bound_kb", kp,
			fmt.Sprintf(`Um ímã permanente uniformemente magnetizado tem módulo de magnetização $M = %d\text{ kA/m}$ orientado a um ângulo de %d graus em relação ao vetor unitário normal externo $\hat{\mathbf{n}}$ de uma face plana de contorno. Calcule o módulo da densidade de corrente superficial ligada $K_b$ nessa face em kA/m. Arredonde para 2 casas decimais.`, mKam, theta),
			ansStr,
			fmt.Sprintf(`Usando $\mathbf{K}_b = \mathbf{M} \times \hat{\mathbf{n}}$, o módulo é $K_b = M \sin\theta = (%d)\sin(%d^\circ) = %s$ kA/m.`, mKam, theta, ansStr),
			physicsMeta{
				unit: "kA/m", dimension: "I L^-1",
				signConvention: "produto vetorial pela regra da mão direita M x n-hat com a normal externa",
				coordinates:    "ângulo theta entre a magnetização M e a normal externa da face",
				modelValidity:  "superfície de contorno magnetizada macroscópica",
				limitingCase:   "K_b = 0 quando M é perpendicular à face; K_b = M quando paralelo à face",
			},
			map[string]string{"M_kAm": strconv.Itoa(mKam), "theta_deg": strconv.Itoa(theta)},
		)
	case 2:
		kCoeff := randRange(10, 95) // kA/m^3
		sCm := randRange(2, 35)
		// M = k * s^2 phi-hat -> J_b,z = (1/s) d(s * k s^2)/ds = 3 k s in kA/m^2 = 3 * kCoeff * (sCm/100)
		jbz := 3.0 * float64(kCoeff) * (float64(sCm) / 100.0)
		ansStr := fmt2(jbz)
		return makeProblem("mag_bound_jb", kp,
			fmt.Sprintf(`Uma barra magnética cilíndrica longa ao longo do eixo $z$ possui magnetização azimutal $\mathbf{M}(s) = k s^2\,\hat{\boldsymbol{\phi}}$ com $k = %d\text{ kA/m}^3$ ($s$ em metros). Calcule a densidade de corrente volumétrica ligada axial $J_{b,z} = (\nabla \times \mathbf{M})_z$ no raio $s = %d\text{ cm}$ em $\text{kA/m}^2$. Arredonde para 2 casas decimais.`, kCoeff, sCm),
			ansStr,
			fmt.Sprintf(`Em coordenadas cilíndricas, $J_{b,z} = \frac{1}{s}\frac{d(s M_\phi)}{ds} = 3 k s = 3(%d)(%s\text{ m}) = %s$ $\text{kA/m}^2$.`, kCoeff, fmt2(float64(sCm)/100.0), ansStr),
			physicsMeta{
				unit: "kA/m^2", dimension: "I L^-2",
				signConvention: "J_b,z positivo ao longo de +z a partir do rotacional cilíndrico de M azimutal",
				coordinates:    "coordenada radial cilíndrica s em metros",
				modelValidity:  "magnetização macroscópica suave no interior do cilindro",
				limitingCase:   "J_b = 0 no eixo s = 0; a soma da corrente ligada volumétrica com a superficial é zero",
			},
			map[string]string{"k_kAm3": strconv.Itoa(kCoeff), "s_cm": strconv.Itoa(sCm)},
		)
	default:
		mKam := randRange(20, 220) // kA/m
		rCm := randRange(2, 18)
		lenCm := randRange(10, 65)
		rM := float64(rCm) / 100.0
		lM := float64(lenCm) / 100.0
		// m_tot = (mKam * 1e3) * pi * rM^2 * lM in A*m^2
		mTot := (float64(mKam) * 1e3) * math.Pi * rM * rM * lM
		ansStr := fmt2(mTot)
		return makeProblem("mag_bound_cyl_moment", kp,
			fmt.Sprintf(`Um ímã de barra cilíndrico uniformemente magnetizado de raio %d cm e comprimento %d cm tem magnetização axial $M = %d\text{ kA/m}$. Calcule o momento de dipolo magnético total do ímã em $\text{A}\cdot\text{m}^2$. Arredonde para 2 casas decimais.`, rCm, lenCm, mKam),
			ansStr,
			fmt.Sprintf(`O volume do cilindro é $\mathcal{V} = \pi R^2 L = \pi(%s\text{ m})^2(%s\text{ m})$, resultando em $m_{\text{tot}} = M\mathcal{V} = %s$ $\text{A}\cdot\text{m}^2$.`, fmt2(rM), fmt2(lM), ansStr),
			physicsMeta{
				unit: "A m^2", dimension: "I L^2",
				signConvention: "momento magnético total alinhado com a magnetização axial uniforme",
				coordinates:    "ímã cilíndrico de raio R e comprimento L",
				modelValidity:  "corpo rígido uniformemente magnetizado",
				limitingCase:   "equivalente à corrente superficial de solenoide K_b = M ao redor da parede lateral",
			},
			map[string]string{"R_cm": strconv.Itoa(rCm), "L_cm": strconv.Itoa(lenCm), "M_kAm": strconv.Itoa(mKam)},
		)
	}
}

func genAuxiliaryFieldH(kp int) generator.Problem {
	switch kp {
	case 1:
		turns := randRange(120, 950)
		curr := randRange(2, 35)
		rCm := randRange(5, 45)
		hVal := float64(turns*curr) / (2.0 * math.Pi * (float64(rCm) / 100.0))
		ansStr := fmt2(hVal)
		return makeProblem("mag_h_toroid", kp,
			fmt.Sprintf(`Uma bobina toroidal de %d espiras e raio médio %d cm conduz uma corrente livre estacionária %d A em torno de um núcleo magnético linear. Calcule o módulo do campo magnético auxiliar $H$ no raio médio em A/m. Arredonde para 2 casas decimais.`, turns, rCm, curr),
			ansStr,
			fmt.Sprintf(`Pela lei de Ampère para correntes livres $\oint \mathbf{H}\cdot d\mathbf{l} = N I$, temos $H = N I / (2\pi r) = (%d)(%d) / (2\pi \times %s\text{ m}) = %s$ A/m.`, turns, curr, fmt2(float64(rCm)/100.0), ansStr),
			physicsMeta{
				unit: "A/m", dimension: "I L^-1",
				signConvention: "H azimutal segue a regra da mão direita ao redor das espiras",
				coordinates:    "raio da linha central toroidal r",
				modelValidity:  "toroide simétrico firmemente enrolado (independente da permeabilidade do núcleo linear)",
				limitingCase:   "H = 0 fora do enrolamento toroidal",
			},
			map[string]string{"N": strconv.Itoa(turns), "r_cm": strconv.Itoa(rCm), "I_A": strconv.Itoa(curr)},
		)
	case 2:
		hAm := randRange(40, 850)
		mur := randRange(50, 950)
		// B in mT = mu0 * mur * H * 1e3
		bMt := constMu0 * float64(mur*hAm) * 1e3
		ansStr := fmt2(bMt)
		return makeProblem("mag_h_linear_b", kp,
			fmt.Sprintf(`Dentro de um núcleo magnético linear e isotrópico de permeabilidade relativa $\mu_r = %d$, o campo magnético auxiliar tem módulo $H = %d\text{ A/m}$. Usando $\mu_0 = 4\pi \times 10^{-7}\text{ T}\cdot\text{m/A}$, calcule o campo magnético total $B$ em militeslas (mT). Arredonde para 2 casas decimais.`, mur, hAm),
			ansStr,
			fmt.Sprintf(`Em um meio linear e isotrópico, $B = \mu_0 \mu_r H = (4\pi \times 10^{-7})(%d)(%d) = %s$ mT.`, mur, hAm, ansStr),
			physicsMeta{
				unit: "mT", dimension: "M T^-2 I^-1",
				signConvention: "B se alinha paralelamente a H para permeabilidade positiva",
				coordinates:    "interior de núcleo magnético linear uniforme",
				modelValidity:  "meio magnético linear e isotrópico abaixo da saturação",
				limitingCase:   "reduz-se a B = mu_0 H no vácuo (mu_r = 1)",
			},
			map[string]string{"mu_r": strconv.Itoa(mur), "H_Am": strconv.Itoa(hAm)},
		)
	default:
		hAm := randRange(50, 950)
		mur := randRange(12, 350)
		// M in kA/m = (mur - 1) * H / 1000
		mKam := float64((mur-1)*hAm) / 1000.0
		ansStr := fmt2(mKam)
		return makeProblem("mag_h_magnetization", kp,
			fmt.Sprintf(`Um material magnético mole linear de permeabilidade relativa $\mu_r = %d$ experimenta um campo auxiliar interior $H = %d\text{ A/m}$. Calcule o módulo da magnetização induzida $M$ em kA/m. Arredonde para 2 casas decimais.`, mur, hAm),
			ansStr,
			fmt.Sprintf(`A suscetibilidade magnética é $\chi_m = \mu_r - 1 = %d$, então $M = \chi_m H = (%d)(%d\text{ A/m}) = %s$ kA/m.`, mur-1, mur-1, hAm, ansStr),
			physicsMeta{
				unit: "kA/m", dimension: "I L^-1",
				signConvention: "M = (mu_r - 1) H se alinha com H para mu_r > 1",
				coordinates:    "interior de meio magnético linear e isotrópico",
				modelValidity:  "regime de suscetibilidade linear M = chi_m H",
				limitingCase:   "M = 0 no vácuo onde mu_r = 1",
			},
			map[string]string{"mu_r": strconv.Itoa(mur), "H_Am": strconv.Itoa(hAm)},
		)
	}
}

func genMagneticBoundary(kp int) generator.Problem {
	switch kp {
	case 1:
		mu1 := randRange(1, 12)
		mu2 := randRange(2, 25)
		if mu2 == mu1 {
			mu2++
		}
		h1n := randRange(40, 450)
		h2n := float64(h1n*mu1) / float64(mu2)
		ansStr := fmt2(h2n)
		return makeProblem("mag_bc_normal_h", kp,
			fmt.Sprintf(`Um campo magnético atravessa uma fronteira plana do meio 1 ($\mu_{r1} = %d$) para o meio 2 ($\mu_{r2} = %d$). Se a componente normal do campo auxiliar no meio 1 é $H_{1\perp} = %d\text{ A/m}$, calcule a componente normal $H_{2\perp}$ no meio 2 em A/m. Arredonde para 2 casas decimais.`, mu1, mu2, h1n),
			ansStr,
			fmt.Sprintf(`A continuidade de $B_\perp$ exige $\mu_{r2} H_{2\perp} = \mu_{r1} H_{1\perp}$, resultando em $H_{2\perp} = (%d/%d)(%d) = %s$ A/m.`, mu1, mu2, h1n, ansStr),
			physicsMeta{
				unit: "A/m", dimension: "I L^-1",
				signConvention: "componente normal ao longo do vetor unitário normal do meio 1 para o meio 2",
				coordinates:    "eixo normal através da fronteira magnética plana",
				modelValidity:  "meios magnéticos lineares obedecendo div B = 0",
				limitingCase:   "H_2perp = H_1perp quando mu_r1 = mu_r2",
			},
			map[string]string{"mur1": strconv.Itoa(mu1), "mur2": strconv.Itoa(mu2), "H1n_Am": strconv.Itoa(h1n)},
		)
	case 2:
		mu1 := randRange(1, 8)
		mu2 := randRange(2, 16)
		if mu2 == mu1 {
			mu2++
		}
		b1n := randRange(20, 220) // mT
		b1t := randRange(10, 120) // mT
		b2n := float64(b1n)
		b2t := float64(b1t*mu2) / float64(mu1)
		b2 := math.Hypot(b2n, b2t)
		ansStr := fmt2(b2)
		return makeProblem("mag_bc_total_b", kp,
			fmt.Sprintf(`Em uma interface plana livre de correntes livres do meio 1 ($\mu_{r1} = %d$) para o meio 2 ($\mu_{r2} = %d$), o campo magnético no meio 1 tem componente normal $B_{1\perp} = %d\text{ mT}$ e componente tangencial $B_{1\parallel} = %d\text{ mT}$. Calcule o módulo do campo magnético total $B_2$ no meio 2 em militeslas (mT). Arredonde para 2 casas decimais.`, mu1, mu2, b1n, b1t),
			ansStr,
			fmt.Sprintf(`A continuidade de $B_\perp$ dá $B_{2\perp} = %d$ mT, e a continuidade de $H_\parallel$ ($\mathbf{K}_f = \mathbf{0}$) dá $B_{2\parallel} = (\mu_{r2}/\mu_{r1})B_{1\parallel} = %s$ mT. Assim, $B_2 = \sqrt{B_{2\perp}^2 + B_{2\parallel}^2} = %s$ mT.`, b1n, fmt2(b2t), ansStr),
			physicsMeta{
				unit: "mT", dimension: "M T^-2 I^-1",
				signConvention: "módulo resultante positivo a partir de componentes ortogonais na fronteira",
				coordinates:    "eixos normal e tangencial na interface magnética plana",
				modelValidity:  "meios lineares e isotrópicos com corrente superficial livre nula K_f = 0",
				limitingCase:   "B_2 = B_1 quando mu_r1 = mu_r2",
			},
			map[string]string{"mur1": strconv.Itoa(mu1), "mur2": strconv.Itoa(mu2), "B1n_mT": strconv.Itoa(b1n), "B1t_mT": strconv.Itoa(b1t)},
		)
	default:
		mu1 := randRange(1, 8)
		mu2 := randRange(2, 18)
		if mu2 == mu1 {
			mu2++
		}
		th1 := randRange(10, 65)
		th2 := math.Atan(float64(mu2)/float64(mu1)*math.Tan(deg2rad(float64(th1)))) * 180.0 / math.Pi
		ansStr := fmt2(th2)
		return makeProblem("mag_bc_refraction", kp,
			fmt.Sprintf(`Linhas de campo magnético atravessam uma fronteira plana livre de correntes livres do meio 1 ($\mu_{r1} = %d$) para o meio 2 ($\mu_{r2} = %d$), entrando com ângulo $\theta_1 = %d\text{ graus}$ em relação à normal à interface. Calcule o ângulo refratado $\theta_2$ em relação à normal no meio 2 em graus. Arredonde para 2 casas decimais.`, mu1, mu2, th1),
			ansStr,
			fmt.Sprintf(`A lei de refração magnetostática $\tan\theta_2 = (\mu_{r2}/\mu_{r1})\tan\theta_1 = (%d/%d)\tan(%d^\circ)$ resulta em $\theta_2 = %s$ graus.`, mu2, mu1, th1, ansStr),
			physicsMeta{
				unit: "deg", dimension: "1",
				signConvention: "ângulos medidos a partir da normal à interface em [0, 90) graus",
				coordinates:    "eixo normal da interface plana entre meios magnéticos",
				modelValidity:  "interface livre de corrente entre meios magnéticos lineares isotrópicos",
				limitingCase:   "theta_2 -> 90 graus quando mu_r2/mu_r1 -> infinito (guia de fluxo)",
			},
			map[string]string{"mur1": strconv.Itoa(mu1), "mur2": strconv.Itoa(mu2), "theta1_deg": strconv.Itoa(th1)},
		)
	}
}

func genFerromagnetism(kp int) generator.Problem {
	switch kp {
	case 1:
		// Curie law: chi_m = C / T, M = (C / T) H
		c10 := randRange(5, 85) // C_C = c10/10 K (0.5 to 8.5 K)
		curieC := float64(c10) / 10.0
		tempK := randRange(50, 380)
		hKam := randRange(20, 400) // kA/m -> M in A/m = (curieC / tempK) * hKam * 1000
		mAm := (curieC / float64(tempK)) * float64(hKam) * 1000.0
		ansStr := fmt2(mAm)
		return makeProblem("mag_ferro_curie", kp,
			fmt.Sprintf(`Um sal paramagnético diluído com constante de Curie $C = %s\text{ K}$ é mantido à temperatura absoluta %d K em um campo magnético auxiliar aplicado $H = %d\text{ kA/m}$. Usando a lei de Curie, calcule a magnetização induzida $M$ em A/m. Arredonde para 2 casas decimais.`, fmt1(curieC), tempK, hKam),
			ansStr,
			fmt.Sprintf(`A lei de Curie dá $\chi_m = C/T = %s / %d$ e $M = \chi_m H = (%s/%d)(%d \times 10^3\text{ A/m}) = %s$ A/m.`, fmt1(curieC), tempK, fmt1(curieC), tempK, hKam, ansStr),
			physicsMeta{
				unit: "A/m", dimension: "I L^-1",
				signConvention: "M positivo alinhado com H aplicado para resposta paramagnética",
				coordinates:    "campo magnético aplicado uniforme em equilíbrio térmico de campo fraco",
				modelValidity:  "regime de Curie de campo fraco m B << k_B T acima de qualquer temperatura de ordenamento",
				limitingCase:   "M -> 0 quando T -> infinito; satura em vez de divergir quando T -> 0",
			},
			map[string]string{"C_K": fmt1(curieC), "T_K": strconv.Itoa(tempK), "H_kAm": strconv.Itoa(hKam)},
		)
	case 2:
		turns := randRange(100, 600)
		curr10 := randRange(5, 45) // 0.5 to 4.5 A
		curr := float64(curr10) / 10.0
		lenCm := randRange(25, 95)
		mur := randRange(200, 1500)
		areaCm2 := randRange(2, 25)
		// Phi_B in mWb = mu0 * mur * turns * curr * (areaCm2*1e-4) / (lenCm*1e-2) * 1e3
		phiMwb := constMu0 * float64(mur*turns) * curr * (float64(areaCm2) * 1e-4) / (float64(lenCm) * 1e-2) * 1e3
		ansStr := fmt2(phiMwb)
		return makeProblem("mag_ferro_core_flux", kp,
			fmt.Sprintf(`Um núcleo toroidal fechado de ferro doce com comprimento médio do caminho %d cm, área de seção transversal %d $\text{cm}^2$ e permeabilidade relativa efetiva $\mu_r = %d$ é enrolado com %d espiras conduzindo %s A. Usando $\mu_0 = 4\pi \times 10^{-7}\text{ T}\cdot\text{m/A}$, calcule o fluxo magnético total $\Phi_B$ no núcleo em miliwebers (mWb). Arredonde para 2 casas decimais.`, lenCm, areaCm2, mur, turns, fmt1(curr)),
			ansStr,
			fmt.Sprintf(`O campo magnético no núcleo é $B = \mu_0 \mu_r N I / \ell$, então $\Phi_B = B A = \mu_0 \mu_r N I A / \ell = %s$ mWb.`, ansStr),
			physicsMeta{
				unit: "mWb", dimension: "M L^2 T^-2 I^-1",
				signConvention: "fluxo positivo circulando em torno do núcleo ferromagnético fechado",
				coordinates:    "circuito magnético toroidal fechado de comprimento médio l",
				modelValidity:  "ponto de operação linear não saturado de núcleo ferromagnético doce",
				limitingCase:   "o fluxo escala diretamente com mu_r até que a saturação dos domínios ocorra",
			},
			map[string]string{"l_cm": strconv.Itoa(lenCm), "A_cm2": strconv.Itoa(areaCm2), "mu_r": strconv.Itoa(mur), "N": strconv.Itoa(turns), "I_A": fmt1(curr)},
		)
	default:
		lenCm := randRange(20, 80)
		mur := randRange(400, 2000)
		gMm10 := randRange(5, 45) // 0.5 to 4.5 mm
		gMm := float64(gMm10) / 10.0
		turns := randRange(120, 500)
		curr10 := randRange(10, 50) // 1.0 to 5.0 A
		curr := float64(curr10) / 10.0
		// l_eff = (lenCm*1e-2)/mur + gMm*1e-3; B_gap = mu0 * turns * curr / l_eff in mT
		lEff := (float64(lenCm)*1e-2)/float64(mur) + gMm*1e-3
		bGapMt := constMu0 * float64(turns) * curr / lEff * 1e3
		ansStr := fmt2(bGapMt)
		return makeProblem("mag_ferro_air_gap", kp,
			fmt.Sprintf(`Um núcleo ferromagnético de comprimento médio do núcleo %d cm e $\mu_r = %d$ tem um entreferro estreito de comprimento %s mm e é enrolado com %d espiras conduzindo %s A. Desprezando o espraiamento e usando $\mu_0 = 4\pi \times 10^{-7}\text{ T}\cdot\text{m/A}$, calcule o campo magnético $B$ dentro do entreferro em militeslas (mT). Arredonde para 2 casas decimais.`, lenCm, mur, fmt1(gMm), turns, fmt1(curr)),
			ansStr,
			fmt.Sprintf(`Da relutância do circuito magnético, $B = \mu_0 N I / (\ell_c / \mu_r + g)$ com comprimento efetivo do ar $\ell_{\text{eff}} = %s$ mm, resultando em $B = %s$ mT.`, fmt2(lEff*1e3), ansStr),
			physicsMeta{
				unit: "mT", dimension: "M T^-2 I^-1",
				signConvention: "campo magnético uniforme através do entreferro estreito",
				coordinates:    "circuito magnético em série de núcleo mais entreferro",
				modelValidity:  "entreferro estreito g << sqrt(A) com espraiamento desprezível e núcleo linear",
				limitingCase:   "o entreferro domina quando g >> l_c / mu_r; reduz-se ao núcleo fechado quando g -> 0",
			},
			map[string]string{"lc_cm": strconv.Itoa(lenCm), "mu_r": strconv.Itoa(mur), "g_mm": fmt1(gMm), "N": strconv.Itoa(turns), "I_A": fmt1(curr)},
		)
	}
}
