package electromagnetism

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func electrodynamicsConcepts() []emGen {
	return []emGen{
		{id: "em.edyn.faraday_law", label: "lei de Faraday da indução eletromagnética", gen: genFaradayLaw},
		{id: "em.edyn.lenz_motional", label: "lei de Lenz e fem de movimento", gen: genLenzMotional},
		{id: "em.edyn.self_inductance", label: "autoindutância e energia do campo magnético", gen: genSelfInductance},
		{id: "em.edyn.mutual_inductance", label: "indutância mútua e transformadores acoplados", gen: genMutualInductance},
		{id: "em.edyn.displacement_current", label: "corrente de deslocamento de Maxwell", gen: genDisplacementCurrent},
		{id: "em.edyn.maxwell_differential", label: "equações de Maxwell na forma diferencial", gen: genMaxwellDifferential},
		{id: "em.edyn.maxwell_integral", label: "equações de Maxwell na forma integral e meios materiais", gen: genMaxwellIntegral},
		{id: "em.edyn.poynting_theorem", label: "vetor de Poynting e balanço de energia eletromagnética", gen: genPoyntingTheorem},
		{id: "em.edyn.em_momentum", label: "momento eletromagnético e tensor de tensões de Maxwell", gen: genEmMomentum},
		{id: "em.edyn.gauge_potentials", label: "Potenciais eletrodinâmicos e calibre de Lorenz", gen: genGaugePotentials},
	}
}

func genFaradayLaw(kp int) generator.Problem {
	switch kp {
	case 1:
		turns := randRange(5, 65)
		bMt := randRange(25, 650)
		areaCm2 := randRange(15, 250)
		theta := randRange(10, 75)
		// N * Phi_B in mWb = turns * (bMt*1e-3) * (areaCm2*1e-4) * cos * 1e3 = turns * bMt * areaCm2 * 1e-4 * cos
		linkage := float64(turns*bMt*areaCm2) * 1e-4 * math.Cos(deg2rad(float64(theta)))
		ansStr := fmt2(linkage)
		return makeProblem("edyn_faraday_flux", kp,
			fmt.Sprintf(`Uma bobina plana de %d espiras firmemente enroladas e área de %d $\text{cm}^2$ está imersa em um campo magnético uniforme de %d mT com a normal à sua área inclinada %d graus em relação a $\mathbf{B}$. Calcule o enlace de fluxo magnético total $N\Phi_B$ em miliwebers (mWb). Arredonde para 2 casas decimais.`, turns, areaCm2, bMt, theta),
			ansStr,
			fmt.Sprintf(`O enlace de fluxo magnético é $N\Phi_B = N B A \cos\theta = (%d)(%d \times 10^{-3}\text{ T})(%d \times 10^{-4}\text{ m}^2)\cos(%d^\circ) = %s$ mWb.`, turns, bMt, areaCm2, theta, ansStr),
			physicsMeta{
				unit: "mWb", dimension: "M L^2 T^-2 I^-1",
				signConvention: "fluxo positivo quando B está alinhado dentro de 90 graus da normal da espira pela regra da mão direita",
				coordinates:    "ângulo teta entre B uniforme e a normal da bobina plana",
				modelValidity:  "campo magnético uniforme sobre uma bobina planar de múltiplas espiras",
				limitingCase:   "o fluxo se anula em teta = 90 graus e é máximo em teta = 0",
			},
			map[string]string{"N": strconv.Itoa(turns), "A_cm2": strconv.Itoa(areaCm2), "B_mT": strconv.Itoa(bMt), "theta_deg": strconv.Itoa(theta)},
		)
	case 2:
		turns := randRange(10, 120)
		areaCm2 := randRange(20, 300)
		dbDt10 := randRange(5, 95) // 0.5 to 9.5 T/s
		dbDt := float64(dbDt10) / 10.0
		// |EMF| = turns * (areaCm2*1e-4) * dbDt in V
		emf := float64(turns) * (float64(areaCm2) * 1e-4) * dbDt
		ansStr := fmt2(emf)
		return makeProblem("edyn_faraday_emf", kp,
			fmt.Sprintf(`Uma bobina planar estacionária de %d espiras e área de %d $\text{cm}^2$ está perpendicular a um campo magnético uniforme que varia linearmente a %s T/s. Calcule o módulo da fem induzida em volts. Arredonde para 2 casas decimais.`, turns, areaCm2, fmt1(dbDt)),
			ansStr,
			fmt.Sprintf(`A lei de Faraday dá $|\mathcal{E}| = N A |dB/dt| = (%d)(%d \times 10^{-4}\text{ m}^2)(%s\text{ T/s}) = %s$ V.`, turns, areaCm2, fmt1(dbDt), ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "módulo da fem induzida (o sinal se opõe à variação do fluxo pela lei de Lenz)",
				coordinates:    "normal da bobina paralela ao campo uniforme variável B(t)",
				modelValidity:  "indução de Faraday quase-estática com reação de autoindutância desprezível",
				limitingCase:   "fem = 0 sempre que dB/dt = 0, independentemente de quão grande seja o B estático",
			},
			map[string]string{"N": strconv.Itoa(turns), "A_cm2": strconv.Itoa(areaCm2), "dBdt_Ts": fmt1(dbDt)},
		)
	default:
		rSolCm := randRange(8, 30)
		rObsCm := randRange(rSolCm+5, 85)
		dbDt10 := randRange(10, 150) // 1.0 to 15.0 T/s
		dbDt := float64(dbDt10) / 10.0
		// Outside solenoid: E = (R^2 / (2 r)) |dB/dt| in mV/m = (rSolCm^2 / (2*rObsCm)) * 1e-2 * dbDt * 1e3 = 5 * rSolCm^2 * dbDt / rObsCm
		eMvm := (float64(rSolCm*rSolCm) * 1e-4 / (2.0 * float64(rObsCm) * 1e-2)) * dbDt * 1e3
		ansStr := fmt2(eMvm)
		return makeProblem("edyn_faraday_solenoid_e", kp,
			fmt.Sprintf(`Um solenoide cilíndrico longo de raio $R = %d\text{ cm}$ tem um campo magnético axial variando a %s T/s. Calcule o módulo do campo elétrico azimutal induzido fora do solenoide a uma distância radial $r = %d\text{ cm}$ em mV/m. Arredonde para 2 casas decimais.`, rSolCm, fmt1(dbDt), rObsCm),
			ansStr,
			fmt.Sprintf(`Aplicando $\oint \mathbf{E}\cdot d\mathbf{l} = -d\Phi_B/dt$ ao raio $r > R$ obtém-se $E(2\pi r) = \pi R^2 |dB/dt|$, logo $E = R^2 |dB/dt| / (2r) = %s$ mV/m.`, ansStr),
			physicsMeta{
				unit: "mV/m", dimension: "M L T^-3 I^-1",
				signConvention: "campo elétrico azimutal não conservativo que se opõe ao aumento do fluxo",
				coordinates:    "raio cilíndrico r > R fora do solenoide longo",
				modelValidity:  "solenoide longo quase-estático com campo magnético exterior desprezível",
				limitingCase:   "decai como 1/r fora de R apesar de B = 0 localmente",
			},
			map[string]string{"R_cm": strconv.Itoa(rSolCm), "dBdt_Ts": fmt1(dbDt), "r_cm": strconv.Itoa(rObsCm)},
		)
	}
}

func genLenzMotional(kp int) generator.Problem {
	switch kp {
	case 1:
		bMt := randRange(40, 850)
		lenCm := randRange(15, 95)
		speed10 := randRange(12, 95) // 1.2 to 9.5 m/s
		speed := float64(speed10) / 10.0
		emf := (float64(bMt) * 1e-3) * (float64(lenCm) * 1e-2) * speed
		ansStr := fmt2(emf)
		return makeProblem("edyn_lenz_motional_emf", kp,
			fmt.Sprintf(`Uma barra metálica reta de comprimento %d cm desliza a velocidade constante %s m/s perpendicularmente tanto ao seu comprimento quanto a um campo magnético uniforme de %d mT. Calcule a fem motriz desenvolvida entre suas extremidades em volts. Arredonde para 2 casas decimais.`, lenCm, fmt1(speed), bMt),
			ansStr,
			fmt.Sprintf(`A fem motriz é $\mathcal{E} = B L v = (%d \times 10^{-3}\text{ T})(%s\text{ m})(%s\text{ m/s}) = %s$ V.`, bMt, fmt2(float64(lenCm)/100.0), fmt1(speed), ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "o terminal positivo fica na extremidade v x B da barra deslizante",
				coordinates:    "eixo da barra L, velocidade v e campo B mutuamente perpendiculares",
				modelValidity:  "condutor rígido não relativístico movendo-se através de B estático uniforme",
				limitingCase:   "fem = 0 quando v = 0 ou quando a barra se move paralelamente a B",
			},
			map[string]string{"L_cm": strconv.Itoa(lenCm), "v_ms": fmt1(speed), "B_mT": strconv.Itoa(bMt)},
		)
	case 2:
		bMt := randRange(100, 900)
		lenCm := randRange(20, 95)
		speed10 := randRange(15, 85)
		speed := float64(speed10) / 10.0
		res := randRange(2, 35)
		bT := float64(bMt) * 1e-3
		lM := float64(lenCm) * 1e-2
		// F_brake in mN = B^2 L^2 v / R * 1e3
		fMn := (bT * bT * lM * lM * speed / float64(res)) * 1e3
		ansStr := fmt2(fMn)
		return makeProblem("edyn_lenz_braking", kp,
			fmt.Sprintf(`Uma barra condutora de comprimento %d cm desliza a velocidade constante %s m/s ao longo de trilhos paralelos sem atrito conectados por um resistor de %d $\Omega$ dentro de um campo magnético perpendicular de %d mT. Calcule o módulo da força de frenagem magnética de Lenz que se opõe ao seu movimento em milinewtons (mN). Arredonde para 2 casas decimais.`, lenCm, fmt1(speed), res, bMt),
			ansStr,
			fmt.Sprintf(`A corrente induzida é $I = B L v / R$, produzindo a força de frenagem magnética $F_{\text{brake}} = I L B = B^2 L^2 v / R = %s$ mN.`, ansStr),
			physicsMeta{
				unit: "mN", dimension: "M L T^-2",
				signConvention: "a força de frenagem se opõe estritamente à velocidade v da barra pela lei de Lenz",
				coordinates:    "movimento unidimensional sobre trilhos perpendicular a B uniforme",
				modelValidity:  "circuito de trilhos com indutância zero e resistência total R",
				limitingCase:   "F_brake -> 0 quando R -> infinito (circuito aberto); potência mecânica F v = I^2 R",
			},
			map[string]string{"L_cm": strconv.Itoa(lenCm), "v_ms": fmt1(speed), "R_ohm": strconv.Itoa(res), "B_mT": strconv.Itoa(bMt)},
		)
	default:
		turns := randRange(15, 120)
		bMt := randRange(40, 650)
		areaCm2 := randRange(25, 250)
		omega := randRange(20, 220)
		emfMax := float64(turns) * (float64(bMt) * 1e-3) * (float64(areaCm2) * 1e-4) * float64(omega)
		ansStr := fmt2(emfMax)
		return makeProblem("edyn_lenz_generator", kp,
			fmt.Sprintf(`Uma bobina de gerador CA com %d espiras e área de %d $\text{cm}^2$ gira a velocidade angular %d rad/s em torno de um eixo perpendicular a um campo magnético uniforme de %d mT. Calcule a fem induzida de pico $\mathcal{E}_{\max}$ em volts. Arredonde para 2 casas decimais.`, turns, areaCm2, omega, bMt),
			ansStr,
			fmt.Sprintf(`Derivar $\Phi_B(t) = B A \cos(\omega t)$ resulta em uma fem de pico $\mathcal{E}_{\max} = N B A \omega = (%d)(%d \times 10^{-3})(%d \times 10^{-4})(%d) = %s$ V.`, turns, bMt, areaCm2, omega, ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "amplitude de pico da fem senoidal alternada",
				coordinates:    "eixo de rotação perpendicular ao campo magnético uniforme B",
				modelValidity:  "bobina geradora rotativa ideal sem carga",
				limitingCase:   "EMF_max escala linearmente com ômega e se anula quando a rotação para",
			},
			map[string]string{"N": strconv.Itoa(turns), "A_cm2": strconv.Itoa(areaCm2), "omega_rads": strconv.Itoa(omega), "B_mT": strconv.Itoa(bMt)},
		)
	}
}

func genSelfInductance(kp int) generator.Problem {
	switch kp {
	case 1:
		turns := randRange(200, 1200)
		areaCm2 := randRange(10, 90)
		lenCm := randRange(15, 75)
		// L in mH = mu0 * N^2 * (areaCm2*1e-4) / (lenCm*1e-2) * 1e3
		lMh := constMu0 * float64(turns*turns) * (float64(areaCm2) * 1e-4) / (float64(lenCm) * 1e-2) * 1e3
		ansStr := fmt2(lMh)
		return makeProblem("edyn_self_solenoid_l", kp,
			fmt.Sprintf(`Um longo solenoide de núcleo de ar de comprimento %d cm e área de seção transversal %d $\text{cm}^2$ tem %d espiras uniformemente enroladas. Usando $\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$, calcule sua autoindutância $L$ em milihenries (mH). Arredonde para 2 casas decimais.`, lenCm, areaCm2, turns),
			ansStr,
			fmt.Sprintf(`A autoindutância do solenoide é $L = \mu_0 N^2 A / \ell = (4\pi \times 10^{-7})(%d)^2(%d \times 10^{-4}) / (%s\text{ m}) = %s$ mH.`, turns, areaCm2, fmt2(float64(lenCm)/100.0), ansStr),
			physicsMeta{
				unit: "mH", dimension: "M L^2 T^-2 I^-2",
				signConvention: "indutância L > 0 depende puramente da geometria e da permeabilidade do núcleo",
				coordinates:    "solenoide cilíndrico longo de comprimento l e área A",
				modelValidity:  "solenoide longo de núcleo de ar com franjamento de extremidade desprezível",
				limitingCase:   "L escala quadraticamente com o número de espiras N^2",
			},
			map[string]string{"l_cm": strconv.Itoa(lenCm), "A_cm2": strconv.Itoa(areaCm2), "N": strconv.Itoa(turns)},
		)
	case 2:
		lMh := randRange(10, 240)
		curr10 := randRange(15, 95) // 1.5 to 9.5 A
		curr := float64(curr10) / 10.0
		// U_B in mJ = 0.5 * L_mH * I^2
		uMj := 0.5 * float64(lMh) * curr * curr
		ansStr := fmt2(uMj)
		return makeProblem("edyn_self_energy", kp,
			fmt.Sprintf(`Um indutor de autoindutância $L = %d\text{ mH}$ conduz uma corrente estacionária de %s A. Calcule a energia magnética $U_B$ armazenada no indutor em milijoules (mJ). Arredonde para 2 casas decimais.`, lMh, fmt1(curr)),
			ansStr,
			fmt.Sprintf(`A energia magnética armazenada é $U_B = \frac{1}{2} L I^2 = 0.5(%d\text{ mH})(%s\text{ A})^2 = %s$ mJ.`, lMh, fmt1(curr), ansStr),
			physicsMeta{
				unit: "mJ", dimension: "M L^2 T^-2",
				signConvention: "energia magnética armazenada U_B >= 0",
				coordinates:    "indutor linear concentrado conduzindo corrente estacionária I",
				modelValidity:  "bobina linear de indutância constante abaixo da saturação do núcleo",
				limitingCase:   "U_B escala quadraticamente com I e se anula em I = 0",
			},
			map[string]string{"L_mH": strconv.Itoa(lMh), "I_A": fmt1(curr)},
		)
	default:
		bMt := randRange(50, 950)
		volL := randRange(2, 45) // liters = 1e-3 m^3
		bT := float64(bMt) * 1e-3
		// U_B in J = (B^2 / (2 mu0)) * (volL * 1e-3)
		uJ := (bT * bT / (2.0 * constMu0)) * (float64(volL) * 1e-3)
		ansStr := fmt2(uJ)
		return makeProblem("edyn_self_field_energy", kp,
			fmt.Sprintf(`Um campo magnético uniforme de magnitude %d mT preenche o furo evacuado de um ímã supercondutor de volume %d L ($%d \times 10^{-3}\text{ m}^3$). Usando $\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$, calcule a energia total do campo magnético armazenada nesse volume em joules. Arredonde para 2 casas decimais.`, bMt, volL, volL),
			ansStr,
			fmt.Sprintf(`A densidade de energia magnética no vácuo é $u_B = B^2 / (2\mu_0)$. Multiplicando pelo volume $\mathcal{V} = %d \times 10^{-3}$ $\text{m}^3$ obtém-se $U_B = %s$ J.`, volL, ansStr),
			physicsMeta{
				unit: "J", dimension: "M L^2 T^-2",
				signConvention: "energia volumétrica positiva do campo magnético",
				coordinates:    "região de campo magnético uniforme de volume V no vácuo",
				modelValidity:  "magnetostática no vácuo",
				limitingCase:   "u_B escala como B^2 e se anula quando B = 0",
			},
			map[string]string{"B_mT": strconv.Itoa(bMt), "V_L": strconv.Itoa(volL)},
		)
	}
}

func genMutualInductance(kp int) generator.Problem {
	switch kp {
	case 1:
		l1 := randRange(10, 140)
		l2 := randRange(10, 140)
		kPct := randRange(25, 98) // k = kPct/100
		k := float64(kPct) / 100.0
		mMh := k * math.Sqrt(float64(l1*l2))
		ansStr := fmt2(mMh)
		return makeProblem("edyn_mut_coupling", kp,
			fmt.Sprintf(`Duas bobinas acopladas têm autoindutâncias $L_1 = %d\text{ mH}$ e $L_2 = %d\text{ mH}$ com coeficiente de acoplamento $k = %s$. Calcule sua indutância mútua $M$ em milihenries (mH). Arredonde para 2 casas decimais.`, l1, l2, fmt2(k)),
			ansStr,
			fmt.Sprintf(`Aplicando $M = k\sqrt{L_1 L_2} = (%s)\sqrt{(%d)(%d)}$ obtém-se $M = %s$ mH.`, fmt2(k), l1, l2, ansStr),
			physicsMeta{
				unit: "mH", dimension: "M L^2 T^-2 I^-2",
				signConvention: "magnitude da indutância mútua M_12 = M_21 <= sqrt(L_1 L_2)",
				coordinates:    "par de bobinas magneticamente acopladas",
				modelValidity:  "acoplamento magnético linear sem perdas com 0 <= k <= 1",
				limitingCase:   "M = 0 para bobinas desacopladas (k = 0); M = sqrt(L_1 L_2) para acoplamento perfeito",
			},
			map[string]string{"L1_mH": strconv.Itoa(l1), "L2_mH": strconv.Itoa(l2), "k": fmt2(k)},
		)
	case 2:
		n1 := randRange(100, 900)
		n2 := randRange(40, 800)
		v1 := randRange(24, 240)
		v2 := float64(v1*n2) / float64(n1)
		ansStr := fmt2(v2)
		return makeProblem("edyn_mut_transformer_v", kp,
			fmt.Sprintf(`Um transformador CA ideal tem %d espiras no primário e %d espiras no secundário. Se o enrolamento primário é alimentado com %d V (RMS), calcule a tensão RMS de circuito aberto no secundário $V_2$ em volts. Arredonde para 2 casas decimais.`, n1, n2, v1),
			ansStr,
			fmt.Sprintf(`Fluxo igual por espira dá $V_2 = V_1(N_2 / N_1) = %d(%d / %d) = %s$ V.`, v1, n2, n1, ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "magnitude da tensão RMS correspondendo à razão de espiras",
				coordinates:    "transformador CA ideal de dois enrolamentos sem perdas",
				modelValidity:  "transformador ideal (k = 1, resistência e perdas no núcleo desprezíveis, alimentação CA)",
				limitingCase:   "V_2 = V_1 para transformador de isolação 1:1; falha em CC (f = 0)",
			},
			map[string]string{"N1": strconv.Itoa(n1), "N2": strconv.Itoa(n2), "V1_V": strconv.Itoa(v1)},
		)
	default:
		n1 := randRange(80, 600)
		n2 := randRange(40, 350)
		rLoad := randRange(4, 95)
		ratio := float64(n1) / float64(n2)
		rIn := ratio * ratio * float64(rLoad)
		ansStr := fmt2(rIn)
		return makeProblem("edyn_mut_impedance", kp,
			fmt.Sprintf(`Um transformador CA ideal com %d espiras no primário e %d espiras no secundário alimenta uma carga puramente resistiva $R_L = %d\,\Omega$ conectada aos terminais do secundário. Calcule a resistência de entrada refletida $R_{\text{in}}$ vista nos terminais do primário em ohms ($\Omega$). Arredonde para 2 casas decimais.`, n1, n2, rLoad),
			ansStr,
			fmt.Sprintf(`A impedância reflete quadraticamente com a razão de espiras: $R_{\text{in}} = (N_1 / N_2)^2 R_L = (%d/%d)^2 (%d) = %s$ $\Omega$.`, n1, n2, rLoad, ansStr),
			physicsMeta{
				unit: "ohm", dimension: "M L^2 T^-3 I^-2",
				signConvention: "impedância resistiva refletida positiva",
				coordinates:    "portas primária-secundária de transformador ideal acoplado",
				modelValidity:  "transformador CA ideal sem perdas",
				limitingCase:   "R_in = R_L quando N_1 = N_2",
			},
			map[string]string{"N1": strconv.Itoa(n1), "N2": strconv.Itoa(n2), "RL_ohm": strconv.Itoa(rLoad)},
		)
	}
}

func genDisplacementCurrent(kp int) generator.Problem {
	switch kp {
	case 1:
		dEdt := randRange(10, 250)   // in 10^12 V/(m*s)
		kappa10 := randRange(10, 85) // 1.0 to 8.5
		kappa := float64(kappa10) / 10.0
		// J_d = kappa * eps0 * (dEdt * 1e12) = kappa * 8.854 * dEdt A/m^2
		jd := kappa * constEps0 * (float64(dEdt) * 1e12)
		ansStr := fmt2(jd)
		return makeProblem("edyn_disp_jd", kp,
			fmt.Sprintf(`Dentro de um dielétrico linear de constante dielétrica $\kappa = %s$, um campo elétrico uniforme aumenta a uma taxa de $%d \times 10^{12}\text{ V/(m}\cdot\text{s)}$. Usando $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$, calcule a densidade de corrente de deslocamento $J_d = \kappa \varepsilon_0\,dE/dt$ em $\text{A/m}^2$. Arredonde para 2 casas decimais.`, fmt1(kappa), dEdt),
			ansStr,
			fmt.Sprintf(`Multiplicando $\kappa \varepsilon_0 (dE/dt) = (%s)(8.854 \times 10^{-12})(%d \times 10^{12})$ obtém-se $J_d = %s$ $\text{A/m}^2$.`, fmt1(kappa), dEdt, ansStr),
			physicsMeta{
				unit: "A/m^2", dimension: "I L^-2",
				signConvention: "J_d aponta na direção de dE/dt",
				coordinates:    "campo elétrico uniforme variável no tempo dentro do dielétrico",
				modelValidity:  "dielétrico linear isotrópico com dispersão desprezível",
				limitingCase:   "J_d = 0 no limite estático dE/dt = 0",
			},
			map[string]string{"kappa": fmt1(kappa), "dEdt_1e12": strconv.Itoa(dEdt)},
		)
	case 2:
		cPf := randRange(25, 450)
		dvDt := randRange(10, 180) // kV/s = 1e3 V/s
		// I_d in uA = (cPf*1e-12) * (dvDt*1e3) * 1e6 = cPf * dvDt * 1e-3
		idUa := float64(cPf*dvDt) * 1e-3
		ansStr := fmt2(idUa)
		return makeProblem("edyn_disp_cap_id", kp,
			fmt.Sprintf(`A tensão através de um capacitor de placas paralelas de %d pF aumenta linearmente a %d kV/s. Calcule a corrente de deslocamento total $I_d$ que atravessa o espaço entre as placas em microampères ($\mu\text{A}$). Arredonde para 2 casas decimais.`, cPf, dvDt),
			ansStr,
			fmt.Sprintf(`No espaço de um capacitor, $I_d = \varepsilon_0 d\Phi_E/dt = C\,dV/dt = (%d \times 10^{-12}\text{ F})(%d \times 10^3\text{ V/s}) = %s$ $\mu\text{A}$.`, cPf, dvDt, ansStr),
			physicsMeta{
				unit: "uA", dimension: "I",
				signConvention: "corrente de deslocamento positiva iguala a corrente do fio de carga",
				coordinates:    "espaço entre placas de capacitor de placas paralelas",
				modelValidity:  "capacitor ideal com fuga de borda desprezível",
				limitingCase:   "I_d é identicamente igual à corrente de condução no fio I = dQ/dt",
			},
			map[string]string{"C_pF": strconv.Itoa(cPf), "dVdt_kVs": strconv.Itoa(dvDt)},
		)
	default:
		rPlateCm := randRange(10, 45)
		rObsCm := randRange(2, rPlateCm-1)
		curr10 := randRange(10, 120) // 1.0 to 12.0 A
		curr := float64(curr10) / 10.0
		// B in uT = mu0 * I * r / (2*pi*R^2) * 1e6 = 2e-7 * curr * (rObsCm*1e-2) / (rPlateCm*1e-2)^2 * 1e6 = 20 * curr * rObsCm / rPlateCm^2
		bUt := 20.0 * curr * float64(rObsCm) / float64(rPlateCm*rPlateCm)
		ansStr := fmt2(bUt)
		return makeProblem("edyn_disp_cap_b", kp,
			fmt.Sprintf(`Um capacitor de placas paralelas circulares no vácuo com raio das placas $R = %d\text{ cm}$ carrega-se com corrente de fio constante %s A. Desprezando o efeito de borda e usando $\mu_0/(2\pi) = 2 \times 10^{-7}\text{ T}\cdot\text{m/A}$, calcule o módulo do campo magnético induzido dentro do espaço entre as placas no raio $r = %d\text{ cm}$ em $\mu\text{T}$. Arredonde para 2 casas decimais.`, rPlateCm, fmt1(curr), rObsCm),
			ansStr,
			fmt.Sprintf(`A corrente de deslocamento envolvida é $I(r^2/R^2)$, então Ampère-Maxwell dá $B(r) = \mu_0 I r / (2\pi R^2) = %s$ $\mu\text{T}$.`, ansStr),
			physicsMeta{
				unit: "uT", dimension: "M T^-2 I^-1",
				signConvention: "B induzido azimutal seguindo a regra da mão direita com a corrente de deslocamento",
				coordinates:    "raio cilíndrico r < R dentro do espaço do capacitor circular",
				modelValidity:  "campo elétrico uniforme dentro das placas circulares (efeito de borda desprezível)",
				limitingCase:   "B(0) = 0 no eixo central; iguala o campo do fio em r = R",
			},
			map[string]string{"R_cm": strconv.Itoa(rPlateCm), "I_A": fmt1(curr), "r_cm": strconv.Itoa(rObsCm)},
		)
	}
}

func genMaxwellDifferential(kp int) generator.Problem {
	switch kp {
	case 1:
		by := randNonZero(-35, 35)
		cz := randNonZero(-35, 35)
		d := randRange(2, 30)
		ax := -(by + cz)
		ansStr := strconv.Itoa(ax)
		return makeProblem("edyn_maxwell_divb", kp,
			fmt.Sprintf(`Um campo magnético candidato em militeslas é $\mathbf{B}(x, y, z) = a x\,\hat{\mathbf{x}} + (%d y + %d z)\,\hat{\mathbf{y}} + (%d z)\,\hat{\mathbf{z}}$ (coordenadas em metros). Qual valor do coeficiente $a$ (em mT/m) é exigido pela lei de Gauss para o magnetismo $\nabla \cdot \mathbf{B} = 0$? (insira um número exato)`, by, d, cz),
			ansStr,
			fmt.Sprintf(`Tomando o divergente obtém-se $\nabla \cdot \mathbf{B} = a + (%d) + (%d) = 0$, então $a = -(%d + (%d)) = %s$ mT/m.`, by, cz, by, cz, ansStr),
			physicsMeta{
				unit: "mT/m", dimension: "M L^-1 T^-2 I^-1",
				signConvention: "divergente exatamente nulo exige que as derivadas espaciais diagonais somem zero",
				coordinates:    "coordenadas cartesianas 3D (x, y, z)",
				modelValidity:  "lei universal de divergência de Maxwell (sem monopolos magnéticos)",
				limitingCase:   "preservado automaticamente para todo tempo pela lei de Faraday",
			},
			map[string]string{"by": strconv.Itoa(by), "d": strconv.Itoa(d), "cz": strconv.Itoa(cz)},
		)
	case 2:
		k1 := randRange(4, 45)
		k2 := randNonZero(-30, 30)
		tVal := randRange(2, 15)
		// E = (k2 * y * t) x-hat + (k1 * x * t) y-hat  -> (curl E)_z = k1*t - k2*t -> dB_z/dt = -(k1 - k2)*t
		if k1 == k2 {
			k1 += 5
		}
		dbzDt := -(k1 - k2) * tVal
		ansStr := strconv.Itoa(dbzDt)
		return makeProblem("edyn_maxwell_faraday_curl", kp,
			fmt.Sprintf(`Em uma região do espaço, o campo elétrico em V/m é $\mathbf{E}(x, y, t) = (%d y t)\,\hat{\mathbf{x}} + (%d x t)\,\hat{\mathbf{y}}$ (com $x, y$ em metros e $t$ em segundos). Usando a lei de Faraday diferencial $\nabla \times \mathbf{E} = -\partial\mathbf{B}/\partial t$, calcule $\partial B_z/\partial t$ em $t = %d\text{ s}$ em T/s. (insira um número exato)`, k2, k1, tVal),
			ansStr,
			fmt.Sprintf(`A componente $z$ do rotacional é $(\nabla\times\mathbf{E})_z = \partial E_y/\partial x - \partial E_x/\partial y = (%d - (%d))t$. Pela lei de Faraday, $\partial B_z/\partial t = -(%d - (%d))(%d) = %s$ T/s.`, k1, k2, k1, k2, tVal, ansStr),
			physicsMeta{
				unit: "T/s", dimension: "M T^-3 I^-1",
				signConvention: "dB/dt = -rot E em coordenadas cartesianas destras",
				coordinates:    "plano espacial xy 2D e tempo t",
				modelValidity:  "lei de Faraday diferencial local exata",
				limitingCase:   "dB_z/dt = 0 em t = 0 ou quando o rotacional de E se anula",
			},
			map[string]string{"k2": strconv.Itoa(k2), "k1": strconv.Itoa(k1), "t_s": strconv.Itoa(tVal)},
		)
	default:
		// Ampere-Maxwell: curl B_z = slope (mT/m), dE_z/dt = rate (10^12 V/(m*s)), solve J_z = (curlB/mu0) - eps0*dEdt in A/m^2
		slopeMt := randRange(2, 35) // mT/m -> curlB/mu0 = (slopeMt*1e-3)/(4*pi*1e-7) = slopeMt * 10000 / (4*pi) ~ 795.77 * slopeMt A/m^2
		rate12 := randRange(5, 85)  // 10^12 V/(m*s) -> eps0*dEdt = 8.854 * rate12 A/m^2
		jz := (float64(slopeMt)*1e-3)/constMu0 - constEps0*(float64(rate12)*1e12)
		ansStr := fmt2(jz)
		return makeProblem("edyn_maxwell_ampere_curl", kp,
			fmt.Sprintf(`Em um ponto no vácuo, $(\nabla \times \mathbf{B})_z = %d\text{ mT/m}$ enquanto o campo elétrico axial varia a uma taxa de $\partial E_z/\partial t = %d \times 10^{12}\text{ V/(m}\cdot\text{s)}$. Usando $\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$ e $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$, calcule a densidade de corrente de condução $J_z$ a partir da lei de Ampère-Maxwell diferencial em $\text{A/m}^2$. Arredonde para 2 casas decimais.`, slopeMt, rate12),
			ansStr,
			fmt.Sprintf(`Resolvendo $\nabla\times\mathbf{B} = \mu_0\mathbf{J} + \mu_0\varepsilon_0\,\partial\mathbf{E}/\partial t$ para $J_z = (\nabla\times\mathbf{B})_z/\mu_0 - \varepsilon_0\,\partial E_z/\partial t$ obtém-se $J_z = %s$ $\text{A/m}^2$.`, ansStr),
			physicsMeta{
				unit: "A/m^2", dimension: "I L^-2",
				signConvention: "J_z positivo ao longo de +z após subtrair a corrente de deslocamento do vácuo",
				coordinates:    "ponto local em coordenadas cartesianas 3D",
				modelValidity:  "lei de Ampère-Maxwell diferencial exata no vácuo",
				limitingCase:   "reduz-se a J_z = (rot B)_z / mu_0 quando dE_z/dt = 0",
			},
			map[string]string{"curlBz_mTm": strconv.Itoa(slopeMt), "dEzdt_1e12": strconv.Itoa(rate12)},
		)
	}
}

func genMaxwellIntegral(kp int) generator.Problem {
	switch kp {
	case 1:
		qf1 := randRange(12, 95)
		qf2 := randNonZero(-45, 75)
		if qf1+qf2 == 0 {
			qf1 += 6
		}
		qb := randRange(-30, 30)
		phiD := qf1 + qf2
		ansStr := strconv.Itoa(phiD)
		return makeProblem("edyn_maxint_gauss_d", kp,
			fmt.Sprintf(`Uma superfície fechada dentro de um dielétrico polarizado envolve cargas livres $q_{f1} = %d\text{ nC}$ e $q_{f2} = %d\text{ nC}$ juntamente com uma carga ligada líquida $q_b = %d\text{ nC}$. Usando a equação de Maxwell integral macroscópica $\oint \mathbf{D}\cdot d\mathbf{A} = Q_{f,\text{enc}}$, calcule o fluxo de deslocamento elétrico líquido para fora $\Phi_D$ em nanocoulombs (nC). (insira um número exato)`, qf1, qf2, qb),
			ansStr,
			fmt.Sprintf(`A carga ligada já está absorvida em $\mathbf{D} = \varepsilon_0\mathbf{E} + \mathbf{P}$, então $\Phi_D = q_{f1} + q_{f2} = %d + (%d) = %s$ nC.`, qf1, qf2, ansStr),
			physicsMeta{
				unit: "nC", dimension: "I T",
				signConvention: "fluxo de deslocamento para fora é igual à carga livre envolvida com sinal",
				coordinates:    "superfície fechada imersa em meio dielétrico",
				modelValidity:  "lei de Gauss macroscópica exata para D em qualquer meio",
				limitingCase:   "independente da carga ligada q_b e da não linearidade do dielétrico",
			},
			map[string]string{"qf1_nC": strconv.Itoa(qf1), "qf2_nC": strconv.Itoa(qf2), "qb_nC": strconv.Itoa(qb)},
		)
	case 2:
		mur := randRange(5, 80)
		areaCm2 := randRange(10, 120)
		dhDt := randRange(20, 250) // kA/(m*s)
		// |oint E dot dl| = dPhi_B/dt = mu0 * mur * A * dH/dt in V
		circE := constMu0 * float64(mur) * (float64(areaCm2) * 1e-4) * (float64(dhDt) * 1e3)
		ansStr := fmt2(circE)
		return makeProblem("edyn_maxint_faraday_media", kp,
			fmt.Sprintf(`Uma espira fechada estacionária que envolve uma área de %d $\text{cm}^2$ envolve um núcleo magnético linear ($\mu_r = %d$) no qual o campo auxiliar perpendicular $H$ varia a uma taxa de %d $\text{kA/(m}\cdot\text{s)}$. Usando $\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$, calcule o módulo da circulação do campo elétrico $|\oint \mathbf{E}\cdot d\mathbf{l}|$ ao longo da espira em volts. Arredonde para 2 casas decimais.`, areaCm2, mur, dhDt),
			ansStr,
			fmt.Sprintf(`Com $B = \mu_0 \mu_r H$, a lei integral de Faraday dá $|\oint \mathbf{E}\cdot d\mathbf{l}| = A\mu_0\mu_r |dH/dt| = %s$ V.`, ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "módulo da circulação do campo elétrico ao longo da espira",
				coordinates:    "espira estacionária delimitando a seção transversal uniforme A do núcleo",
				modelValidity:  "lei integral macroscópica de Faraday em núcleo magnético linear",
				limitingCase:   "reduz-se à indução no vácuo quando mu_r = 1",
			},
			map[string]string{"A_cm2": strconv.Itoa(areaCm2), "mu_r": strconv.Itoa(mur), "dHdt_kAms": strconv.Itoa(dhDt)},
		)
	default:
		rCm := randRange(3, 25)
		jf := randRange(40, 400)     // A/m^2
		kappa10 := randRange(15, 85) // 1.5 to 8.5
		kappa := float64(kappa10) / 10.0
		dEdt := randRange(2, 35) // 10^12 V/(m*s)
		rM := float64(rCm) / 100.0
		area := math.Pi * rM * rM
		iFree := float64(jf) * area
		iDisp := kappa * constEps0 * (float64(dEdt) * 1e12) * area
		hVal := (iFree + iDisp) / (2.0 * math.Pi * rM)
		ansStr := fmt2(hVal)
		return makeProblem("edyn_maxint_ampere_h", kp,
			fmt.Sprintf(`Uma espira amperiana circular de raio %d cm está em um dielétrico linear uniforme ($\kappa = %s$) percorrido por uma densidade de corrente livre perpendicular uniforme $J_f = %d\text{ A/m}^2$ e um campo elétrico paralelo variando a uma taxa de $%d \times 10^{12}\text{ V/(m}\cdot\text{s)}$. Usando $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$, calcule o campo auxiliar azimutal $H$ sobre a espira em A/m. Arredonde para 2 casas decimais.`, rCm, fmt1(kappa), jf, dEdt),
			ansStr,
			fmt.Sprintf(`A densidade de corrente total envolvida é $J_f + \kappa\varepsilon_0\,dE/dt$. Dividindo o fluxo total envolvido $\pi r^2(J_f + \kappa\varepsilon_0\,dE/dt)$ pelo comprimento da circunferência $2\pi r$ obtém-se $H = \frac{r}{2}(J_f + \kappa\varepsilon_0\,dE/dt) = %s$ A/m.`, ansStr),
			physicsMeta{
				unit: "A/m", dimension: "I L^-1",
				signConvention: "H azimutal segue a regra da mão direita com a corrente livre total mais a corrente de deslocamento",
				coordinates:    "espira amperiana circular de raio r em meio uniforme",
				modelValidity:  "lei integral macroscópica de Ampère-Maxwell em dielétrico linear",
				limitingCase:   "reduz-se a H = J_f r / 2 magnetostático quando dE/dt = 0",
			},
			map[string]string{"r_cm": strconv.Itoa(rCm), "kappa": fmt1(kappa), "Jf_Am2": strconv.Itoa(jf), "dEdt_1e12": strconv.Itoa(dEdt)},
		)
	}
}

func genPoyntingTheorem(kp int) generator.Problem {
	switch kp {
	case 1:
		eVm := randRange(40, 850)
		bUt := randRange(2, 65) // uT = 1e-6 T
		// S = E * B / mu0 in W/m^2
		sWm2 := float64(eVm) * (float64(bUt) * 1e-6) / constMu0
		ansStr := fmt2(sWm2)
		return makeProblem("edyn_poynting_flux", kp,
			fmt.Sprintf(`Em um instante no vácuo, campos elétrico e magnético perpendiculares têm módulos $E = %d\text{ V/m}$ e $B = %d\,\mu\text{T}$. Usando $\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$, calcule o módulo do fluxo instantâneo de energia de Poynting $S$ em $\text{W/m}^2$. Arredonde para 2 casas decimais.`, eVm, bUt),
			ansStr,
			fmt.Sprintf(`Para campos ortogonais, $S = E B / \mu_0 = (%d\text{ V/m})(%d \times 10^{-6}\text{ T}) / (4\pi \times 10^{-7}) = %s$ $\text{W/m}^2$.`, eVm, bUt, ansStr),
			physicsMeta{
				unit: "W/m^2", dimension: "M T^-3",
				signConvention: "a direção do fluxo de energia segue a regra da mão direita E x B",
				coordinates:    "vetores E e B ortogonais em um ponto no vácuo",
				modelValidity:  "vetor de Poynting instantâneo no vácuo S = (E x B)/mu_0",
				limitingCase:   "S = 0 quando E e B são paralelos",
			},
			map[string]string{"E_Vm": strconv.Itoa(eVm), "B_uT": strconv.Itoa(bUt)},
		)
	case 2:
		e0 := randRange(80, 950)
		areaMm2 := randRange(2, 55)
		// I = E0^2 / (2 * 377), P in mW = I * (areaMm2 * 1e-6) * 1e3 = I * areaMm2 * 1e-3
		pMw := (float64(e0*e0) / (2.0 * constZ0)) * (float64(areaMm2) * 1e-3)
		ansStr := fmt2(pMw)
		return makeProblem("edyn_poynting_laser", kp,
			fmt.Sprintf(`Um feixe de laser monocromático no vácuo tem amplitude de campo elétrico de pico $E_0 = %d\text{ V/m}$ uniformemente ao longo de uma seção transversal do feixe de área %d $\text{mm}^2$. Usando a impedância de onda do vácuo $Z_0 = 377\,\Omega$, calcule a potência média temporal do feixe em miliwatts (mW). Arredonde para 2 casas decimais.`, e0, areaMm2),
			ansStr,
			fmt.Sprintf(`A irradiância média é $I = E_0^2 / (2 Z_0) = %d^2 / 754$ $\text{W/m}^2$. Multiplicando pela área %d $\times 10^{-6}$ $\text{m}^2$ obtém-se $P = %s$ mW.`, e0, areaMm2, ansStr),
			physicsMeta{
				unit: "mW", dimension: "M L^2 T^-3",
				signConvention: "potência média positiva fluindo ao longo do eixo de propagação do feixe",
				coordinates:    "seção transversal do feixe perpendicular ao vetor de onda de propagação",
				modelValidity:  "onda plana monocromática no vácuo (Z_0 = mu_0 c aprox. 377 ohm)",
				limitingCase:   "a potência escala quadraticamente com a amplitude do campo E_0^2",
			},
			map[string]string{"E0_Vm": strconv.Itoa(e0), "A_mm2": strconv.Itoa(areaMm2)},
		)
	default:
		curr10 := randRange(15, 95) // 1.5 to 9.5 A
		curr := float64(curr10) / 10.0
		volt := randRange(10, 120)
		aMm := randRange(1, 12)
		lenCm := randRange(10, 85)
		// S_in = V * I / (2 * pi * a * L) in kW/m^2
		aM := float64(aMm) * 1e-3
		lM := float64(lenCm) * 1e-2
		sInKw := (float64(volt) * curr / (2.0 * math.Pi * aM * lM)) / 1000.0
		ansStr := fmt2(sInKw)
		return makeProblem("edyn_poynting_resistor", kp,
			fmt.Sprintf(`Um resistor cilíndrico uniforme de raio %d mm e comprimento %d cm conduz corrente estacionária de %s A sob uma queda de potencial de %d V. Calcule o módulo do fluxo de Poynting radialmente para dentro $S$ na superfície cilíndrica externa em $\text{kW/m}^2$. Arredonde para 2 casas decimais.`, aMm, lenCm, fmt1(curr), volt),
			ansStr,
			fmt.Sprintf(`Pelo teorema de Poynting, a potência Joule total $P = V I = %s$ W entra radialmente através da área lateral $2\pi a L$, resultando em $S = V I / (2\pi a L) = %s$ $\text{kW/m}^2$.`, fmt2(float64(volt)*curr), ansStr),
			physicsMeta{
				unit: "kW/m^2", dimension: "M T^-3",
				signConvention: "fluxo de Poynting radialmente para dentro do fio ôhmico",
				coordinates:    "superfície cilíndrica externa de raio a ao longo do resistor de comprimento L",
				modelValidity:  "cilindro ôhmico de corrente contínua estacionária com E axial e B azimutal uniformes",
				limitingCase:   "integrar S sobre 2 pi a L recupera exatamente o aquecimento Joule V I",
			},
			map[string]string{"a_mm": strconv.Itoa(aMm), "L_cm": strconv.Itoa(lenCm), "I_A": fmt1(curr), "V_V": strconv.Itoa(volt)},
		)
	}
}

func genEmMomentum(kp int) generator.Problem {
	switch kp {
	case 1:
		eKvm := randRange(15, 220) // kV/m
		bMt := randRange(5, 120)   // mT
		// g = eps0 * E * B in nN*s/m^3 = 8.854e-12 * (eKvm*1e3) * (bMt*1e-3) * 1e9 = 8.854e-3 * eKvm * bMt
		gNano := constEps0 * (float64(eKvm) * 1e3) * (float64(bMt) * 1e-3) * 1e9
		ansStr := fmt2(gNano)
		return makeProblem("edyn_mom_density", kp,
			fmt.Sprintf(`Em uma região de vácuo, campos elétrico e magnético ortogonais têm módulos $E = %d\text{ kV/m}$ e $B = %d\text{ mT}$. Usando $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$, calcule o módulo da densidade de momento linear eletromagnética $g = \varepsilon_0 E B$ em $\text{nN}\cdot\text{s/m}^3$. Arredonde para 2 casas decimais.`, eKvm, bMt),
			ansStr,
			fmt.Sprintf(`A densidade de momento é $g = \varepsilon_0 E B = (8.854 \times 10^{-12})(%d \times 10^3)(%d \times 10^{-3}) = %s$ $\text{nN}\cdot\text{s/m}^3$.`, eKvm, bMt, ansStr),
			physicsMeta{
				unit: "nN s/m^3", dimension: "M L^-2 T^-1",
				signConvention: "a densidade de momento g aponta ao longo de E x B",
				coordinates:    "vetores E e B ortogonais no vácuo",
				modelValidity:  "densidade de momento eletromagnética exata no vácuo g = S / c^2",
				limitingCase:   "g se anula quando E e B são paralelos",
			},
			map[string]string{"E_kVm": strconv.Itoa(eKvm), "B_mT": strconv.Itoa(bMt)},
		)
	case 2:
		iWm2 := randRange(200, 3600)
		areaM2 := randRange(20, 650)
		rPct := randRange(10, 100) // reflectance R = rPct/100
		refl := float64(rPct) / 100.0
		// F in mN = (1 + R) * I * A / c * 1e3
		fMn := (1.0 + refl) * float64(iWm2*areaM2) / constC * 1e3
		ansStr := fmt2(fMn)
		return makeProblem("edyn_mom_rad_pressure", kp,
			fmt.Sprintf(`Um feixe de luz colimado de intensidade média %d $\text{W/m}^2$ incide sobre uma vela solar plana de área %d $\text{m}^2$ e refletância normal $R = %s$ em incidência normal. Usando $c = 3 \times 10^8\text{ m/s}$, calcule a força de impulso de radiação total sobre a vela em milinewtons (mN). Arredonde para 2 casas decimais.`, iWm2, areaM2, fmt2(refl)),
			ansStr,
			fmt.Sprintf(`A pressão de radiação para refletância $R$ é $P_{\text{rad}} = (1 + R) I / c$, resultando em impulso $F = (1 + %s)(%d)(%d) / (3 \times 10^8) = %s$ mN.`, fmt2(refl), iWm2, areaM2, ansStr),
			physicsMeta{
				unit: "mN", dimension: "M L T^-2",
				signConvention: "força de impulso dirigida ao longo da direção de propagação do feixe incidente",
				coordinates:    "incidência normal sobre vela plana de área A",
				modelValidity:  "onda plana colimada no vácuo com refletância parcial R em [0, 1]",
				limitingCase:   "F = I A/c para absorvedor perfeito (R = 0); F = 2 I A/c para espelho perfeito (R = 1)",
			},
			map[string]string{"I_Wm2": strconv.Itoa(iWm2), "A_m2": strconv.Itoa(areaM2), "R": fmt2(refl)},
		)
	default:
		b10 := randRange(10, 150) // 1.0 to 15.0 T
		bT := float64(b10) / 10.0
		areaCm2 := randRange(10, 95)
		// Magnetic pressure P_B = B^2 / (2 mu0), force in kN = P_B * (areaCm2 * 1e-4) / 1000
		fKn := (bT * bT / (2.0 * constMu0)) * (float64(areaCm2) * 1e-4) / 1000.0
		ansStr := fmt2(fKn)
		return makeProblem("edyn_mom_stress_tensor", kp,
			fmt.Sprintf(`Um campo magnético uniforme intenso de módulo %s T corre paralelo à parede interna plana de uma bobina de ímã supercondutor de área %d $\text{cm}^2$ (com campo desprezível fora da parede). Usando a pressão magnética do tensor de tensões de Maxwell $P_B = B^2 / (2\mu_0)$ e $\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$, calcule a força magnética para fora sobre esse trecho de parede em quilonewtons (kN). Arredonde para 2 casas decimais.`, fmt1(bT), areaCm2),
			ansStr,
			fmt.Sprintf(`A pressão magnética é $P_B = (%s\text{ T})^2 / (2\mu_0)$, então multiplicando pela área %d $\times 10^{-4}$ $\text{m}^2$ obtém-se a força para fora $F = %s$ kN.`, fmt1(bT), areaCm2, ansStr),
			physicsMeta{
				unit: "kN", dimension: "M L T^-2",
				signConvention: "pressão normal para fora empurrando perpendicularmente às linhas de campo magnético",
				coordinates:    "parede plana paralela ao campo uniforme B",
				modelValidity:  "tensor de tensões de Maxwell no vácuo com campo externo desprezível",
				limitingCase:   "a pressão escala quadraticamente como B^2",
			},
			map[string]string{"B_T": fmt1(bT), "A_cm2": strconv.Itoa(areaCm2)},
		)
	}
}

func genGaugePotentials(kp int) generator.Problem {
	switch kp {
	case 1:
		a := randNonZero(-35, 35)
		b := randNonZero(-35, 35)
		c := randNonZero(-35, 35)
		d := randNonZero(-35, 35)
		// V = a*x + b*t, A_x = c*x + d*t -> E_x = -dV/dx - dA_x/dt = -a - d
		if a+d == 0 {
			a += 5
		}
		ex := -(a + d)
		ansStr := strconv.Itoa(ex)
		return makeProblem("edyn_gauge_efield", kp,
			fmt.Sprintf(`Os potenciais eletrodinâmicos em uma dimensão são $V(x, t) = (%d) x + (%d) t$ (volts) e $\mathbf{A}(x, t) = \bigl((%d) x + (%d) t\bigr)\,\hat{\mathbf{x}}\text{ V}\cdot\text{s/m}$ (com $x$ em metros e $t$ em segundos). Calcule a componente física do campo elétrico $E_x$ em V/m. (insira um número exato)`, a, b, c, d),
			ansStr,
			fmt.Sprintf(`Usando $\mathbf{E} = -\nabla V - \partial\mathbf{A}/\partial t$ obtém-se $E_x = -(%d) - (%d) = %s$ V/m.`, a, d, ansStr),
			physicsMeta{
				unit: "V/m", dimension: "M L T^-3 I^-1",
				signConvention: "E = -grad V - dA/dt",
				coordinates:    "espaço-tempo 1D (x, t) em unidades do SI",
				modelValidity:  "representação exata do potencial eletrodinâmico",
				limitingCase:   "reduz-se a E = -grad V quando A é estático (d = 0)",
			},
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d)},
		)
	case 2:
		vCoeff := randRange(10, 95)
		lamCoeff := randNonZero(-40, 40)
		x0 := randRange(1, 12)
		// V = vCoeff * x, Lambda = lamCoeff * x * t -> V' = V - dLambda/dt = (vCoeff - lamCoeff) * x, evaluated at x0
		if vCoeff == lamCoeff {
			vCoeff += 7
		}
		vPrime := (vCoeff - lamCoeff) * x0
		ansStr := strconv.Itoa(vPrime)
		return makeProblem("edyn_gauge_transform", kp,
			fmt.Sprintf(`Partindo do potencial escalar $V(x, t) = %d x$ (volts, $x$ em metros), aplique uma transformação de gauge com função de gauge $\Lambda(x, t) = (%d) x t$ ($\text{V}\cdot\text{s}$). Calcule o potencial escalar transformado $V'(x, t)$ em $x = %d\text{ m}$ em volts. (insira um número exato)`, vCoeff, lamCoeff, x0),
			ansStr,
			fmt.Sprintf(`Sob uma transformação de gauge, $V' = V - \partial\Lambda/\partial t = %d x - (%d) x = %d x$. Em $x = %d$ m, $V' = %s$ V.`, vCoeff, lamCoeff, vCoeff-lamCoeff, x0, ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "V' = V - dLambda/dt acompanhado de A' = A + grad Lambda",
				coordinates:    "coordenada 1D x e tempo t",
				modelValidity:  "invariância de gauge eletromagnética U(1) exata",
				limitingCase:   "os campos físicos E e B permanecem estritamente inalterados para qualquer Lambda suave",
			},
			map[string]string{"vCoeff": strconv.Itoa(vCoeff), "lamCoeff": strconv.Itoa(lamCoeff), "x0": strconv.Itoa(x0)},
		)
	default:
		// Lorenz gauge: div A + (1/c^2) dV/dt = 0 -> given dV/dt in 10^12 V/s and c = 3e8 m/s (c^2 = 9e16), div A in uT = -(dV/dt / c^2) * 1e6 = -(rate12 * 1e12 / 9e16) * 1e6 = -rate12 * 100 / 9
		rate12 := randRange(12, 240)
		// Also include a y-component of A: A = (alpha x) x-hat + (beta y) y-hat (in uT*m = uV*s/m). Given beta (in uT), find alpha so alpha + beta + (1/c^2) dV/dt = 0!
		betaUt := randRange(-60, 60)
		alphaUt := -float64(betaUt) - (float64(rate12)*1e12)/(constC*constC)*1e6
		ansStr := fmt2(alphaUt)
		return makeProblem("edyn_gauge_lorenz", kp,
			fmt.Sprintf(`Em uma região onde $\partial V/\partial t = %d \times 10^{12}\text{ V/s}$ ($c = 3 \times 10^8\text{ m/s}$), um potencial vetorial tem a forma $\mathbf{A}(x, y) = (\alpha x\,\hat{\mathbf{x}} + (%d) y\,\hat{\mathbf{y}})\,\mu\text{V}\cdot\text{s/m}$ ($x, y$ em metros). Encontre o coeficiente $\alpha$ (em $\mu\text{T}$) necessário para satisfazer a condição de gauge de Lorenz $\nabla\cdot\mathbf{A} + c^{-2}\partial V/\partial t = 0$. Arredonde para 2 casas decimais.`, rate12, betaUt),
			ansStr,
			fmt.Sprintf(`Convertendo $c^{-2}\partial V/\partial t = (%d \times 10^{12}) / (9 \times 10^{16}) = %s$ $\mu\text{T}$ e resolvendo $\alpha + (%d) + %s = 0$ obtém-se $\alpha = %s$ $\mu\text{T}$.`, rate12, fmt2((float64(rate12)*1e12)/(constC*constC)*1e6), betaUt, fmt2((float64(rate12)*1e12)/(constC*constC)*1e6), ansStr),
			physicsMeta{
				unit: "uT", dimension: "M T^-2 I^-1",
				signConvention: "gauge de Lorenz div A + (1/c^2) dV/dt = 0",
				coordinates:    "cartesiano 2D (x, y) e tempo t",
				modelValidity:  "gauge de Lorenz relativisticamente covariante no vácuo",
				limitingCase:   "reduz-se ao gauge de Coulomb alpha + beta = 0 quando dV/dt = 0",
			},
			map[string]string{"dVdt_1e12": strconv.Itoa(rate12), "beta_uT": strconv.Itoa(betaUt)},
		)
	}
}
