package electromagnetism

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func dielectricsCircuitsConcepts() []emGen {
	return []emGen{
		{id: "em.diel.capacitance", label: "Capacitância e associações de capacitores", gen: genCapacitance},
		{id: "em.diel.polarization_bound", label: "Polarização de dielétricos e cargas ligadas", gen: genPolarizationBound},
		{id: "em.diel.displacement_field", label: "Deslocamento elétrico D e dielétricos lineares", gen: genDisplacementField},
		{id: "em.diel.boundary_conditions", label: "Condições de contorno eletrostáticas entre dielétricos", gen: genDielectricBoundary},
		{id: "em.diel.current_continuity", label: "Densidade de corrente elétrica e continuidade de carga", gen: genCurrentContinuity},
		{id: "em.diel.ohms_law_resistance", label: "Lei de Ohm, resistividade e efeito Joule", gen: genOhmsLaw},
		{id: "em.diel.kirchhoff_laws", label: "Leis dos nós e das malhas de Kirchhoff", gen: genKirchhoffLaws},
		{id: "em.diel.rc_transients", label: "Transientes de carga e descarga em RC", gen: genRCTransients},
		{id: "em.diel.rlc_oscillations", label: "Resposta transiente e amortecimento em RLC", gen: genRLCOscillations},
		{id: "em.diel.ac_impedance", label: "Fasores e impedância complexa em CA", gen: genACImpedance},
	}
}

func genCapacitance(kp int) generator.Problem {
	switch kp {
	case 1:
		areaCm2 := randRange(40, 450)
		dMm := randRange(1, 12)
		kappa := randRange(1, 12)
		// C in pF = kappa * eps0 * (areaCm2 * 1e-4) / (dMm * 1e-3) * 1e12 = kappa * 8.854 * areaCm2 / (10 * dMm)
		cPf := float64(kappa) * constEps0 * (float64(areaCm2) * 1e-4) / (float64(dMm) * 1e-3) * 1e12
		ansStr := fmt2(cPf)
		return makeProblem("diel_cap_parallel_plate", kp,
			fmt.Sprintf(`Um capacitor de placas paralelas tem área das placas %d $\text{cm}^2$, separação entre placas %d mm e está completamente preenchido com um dielétrico de constante $\kappa = %d$. Usando $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$, calcule sua capacitância em picofarads (pF). Arredonde para 2 casas decimais.`, areaCm2, dMm, kappa),
			ansStr,
			fmt.Sprintf(`Usando $C = \kappa \varepsilon_0 A / d$ com $A = %d \times 10^{-4}$ $\text{m}^2$ e $d = %d \times 10^{-3}$ m, obtém-se $C = %s$ pF.`, areaCm2, dMm, ansStr),
			physicsMeta{
				unit: "pF", dimension: "M^-1 L^-2 T^4 I^2",
				signConvention: "a capacitância é estritamente positiva",
				coordinates:    "placas paralelas separadas por d << sqrt(A)",
				modelValidity:  "dielétrico linear uniforme com efeito de borda desprezível",
				limitingCase:   "reduz-se à capacitância no vácuo eps_0 A/d quando kappa = 1",
			},
			map[string]string{"A_cm2": strconv.Itoa(areaCm2), "d_mm": strconv.Itoa(dMm), "kappa": strconv.Itoa(kappa)},
		)
	case 2:
		c1 := randRange(2, 40)
		c2 := randRange(2, 40)
		c3 := randRange(2, 40)
		ceq := float64(c1*c2)/float64(c1+c2) + float64(c3)
		ansStr := fmt2(ceq)
		return makeProblem("diel_cap_network", kp,
			fmt.Sprintf(`Dois capacitores $C_1 = %d\,\mu\text{F}$ e $C_2 = %d\,\mu\text{F}$ estão conectados em série. Este par em série é ligado em paralelo com $C_3 = %d\,\mu\text{F}$. Calcule a capacitância equivalente da associação em $\mu\text{F}$. Arredonde para 2 casas decimais.`, c1, c2, c3),
			ansStr,
			fmt.Sprintf(`O ramo em série tem $C_{12} = C_1 C_2 / (C_1 + C_2) = %d / %d = %s$ $\mu\text{F}$. Adicionando $C_3 = %d$ $\mu\text{F}$ em paralelo, obtém-se $C_{\text{eq}} = %s$ $\mu\text{F}$.`, c1*c2, c1+c2, fmt2(float64(c1*c2)/float64(c1+c2)), c3, ansStr),
			physicsMeta{
				unit: "uF", dimension: "M^-1 L^-2 T^4 I^2",
				signConvention: "a capacitância equivalente é positiva",
				coordinates:    "associação de capacitores de dois terminais concentrados",
				modelValidity:  "capacitores ideais sem perdas em equilíbrio eletrostático",
				limitingCase:   "o par em série é sempre menor que min(C_1, C_2)",
			},
			map[string]string{"C1_uF": strconv.Itoa(c1), "C2_uF": strconv.Itoa(c2), "C3_uF": strconv.Itoa(c3)},
		)
	default:
		cUf := randRange(4, 95)
		volt := randRange(10, 120)
		uMj := 0.5 * float64(cUf*volt*volt) * 1e-3
		ansStr := fmt2(uMj)
		return makeProblem("diel_cap_energy", kp,
			fmt.Sprintf(`Um capacitor de %d $\mu\text{F}$ é carregado a uma diferença de potencial de %d V. Calcule a energia eletrostática armazenada no capacitor em milijoules (mJ). Arredonde para 2 casas decimais.`, cUf, volt),
			ansStr,
			fmt.Sprintf(`A energia armazenada é $U = \frac{1}{2} C V^2 = \frac{1}{2}(%d \times 10^{-6}\text{ F})(%d\text{ V})^2 = %s$ mJ.`, cUf, volt, ansStr),
			physicsMeta{
				unit: "mJ", dimension: "M L^2 T^-2",
				signConvention: "energia armazenada U >= 0",
				coordinates:    "capacitor de duas placas sob diferença de potencial V",
				modelValidity:  "capacitor linear abaixo da tensão de ruptura do dielétrico",
				limitingCase:   "U escala quadraticamente com V e se anula em V = 0",
			},
			map[string]string{"C_uF": strconv.Itoa(cUf), "V_V": strconv.Itoa(volt)},
		)
	}
}

func genPolarizationBound(kp int) generator.Problem {
	switch kp {
	case 1:
		pMag := randRange(10, 160)
		theta := randRange(10, 80)
		sigmaB := float64(pMag) * math.Cos(deg2rad(float64(theta)))
		ansStr := fmt2(sigmaB)
		return makeProblem("diel_pol_sigma_b", kp,
			fmt.Sprintf(`Um bloco dielétrico uniformemente polarizado tem magnitude de polarização $P = %d\,\mu\text{C/m}^2$ orientada a um ângulo de %d graus em relação à normal unitária externa de uma face plana. Calcule a densidade de carga superficial ligada $\sigma_b$ nessa face em $\mu\text{C/m}^2$. Arredonde para 2 casas decimais.`, pMag, theta),
			ansStr,
			fmt.Sprintf(`Aplicando $\sigma_b = \mathbf{P} \cdot \hat{\mathbf{n}} = P \cos\theta = (%d)\cos(%d^\circ)$ obtém-se %s $\mu\text{C/m}^2$.`, pMag, theta, ansStr),
			physicsMeta{
				unit: "uC/m^2", dimension: "I T L^-2",
				signConvention: "sigma_b = P escalar n-hat usando a normal unitária externa ao dielétrico",
				coordinates:    "fronteira dielétrica plana com normal externa n-chapéu",
				modelValidity:  "polarização macroscópica de meio contínuo",
				limitingCase:   "sigma_b = P quando normal; sigma_b = 0 quando P é paralelo à face",
			},
			map[string]string{"P_uCm2": strconv.Itoa(pMag), "theta_deg": strconv.Itoa(theta)},
		)
	case 2:
		ax := randRange(-35, 35)
		by := randRange(-35, 35)
		cz := randRange(-35, 35)
		if ax+by+cz == 0 {
			ax += 4
		}
		rhoB := -(ax + by + cz)
		ansStr := strconv.Itoa(rhoB)
		return makeProblem("diel_pol_rho_b", kp,
			fmt.Sprintf(`Dentro de um bloco dielétrico, o vetor de polarização em $\mu\text{C/m}^2$ é $\mathbf{P}(x, y, z) = (%d) x\,\hat{\mathbf{x}} + (%d) y\,\hat{\mathbf{y}} + (%d) z\,\hat{\mathbf{z}}$ (com coordenadas em metros). Calcule a densidade volumétrica de carga ligada $\rho_b$ em $\mu\text{C/m}^3$. (insira um número exato)`, ax, by, cz),
			ansStr,
			fmt.Sprintf(`O divergente é $\nabla \cdot \mathbf{P} = %d + (%d) + (%d) = %d$ $\mu\text{C/m}^3$, então $\rho_b = -\nabla \cdot \mathbf{P} = %s$ $\mu\text{C/m}^3$.`, ax, by, cz, ax+by+cz, ansStr),
			physicsMeta{
				unit: "uC/m^3", dimension: "I T L^-3",
				signConvention: "rho_b = -div P",
				coordinates:    "coordenadas cartesianas 3D em metros",
				modelValidity:  "campo de polarização macroscópico suave",
				limitingCase:   "rho_b = 0 para qualquer polarização uniforme",
			},
			map[string]string{"ax": strconv.Itoa(ax), "by": strconv.Itoa(by), "cz": strconv.Itoa(cz)},
		)
	default:
		pMag := randRange(12, 120)
		areaCm2 := randRange(10, 90)
		thickCm := randRange(2, 25)
		// p_tot in nC*m = (pMag * 1e-6 C/m^2) * (areaCm2 * 1e-4 m^2) * (thickCm * 1e-2 m) * 1e9 = pMag * areaCm2 * thickCm * 1e-3
		pTot := float64(pMag*areaCm2*thickCm) * 1e-3
		ansStr := fmt2(pTot)
		return makeProblem("diel_pol_total_dipole", kp,
			fmt.Sprintf(`Uma placa dielétrica uniformemente polarizada tem área de face %d $\text{cm}^2$, espessura %d cm e magnitude de polarização $P = %d\,\mu\text{C/m}^2$. Calcule o momento de dipolo elétrico total da placa em $\text{nC}\cdot\text{m}$. Arredonde para 2 casas decimais.`, areaCm2, thickCm, pMag),
			ansStr,
			fmt.Sprintf(`O volume é $\mathcal{V} = (%d \times 10^{-4}\text{ m}^2)(%d \times 10^{-2}\text{ m})$. Multiplicando por $P = %d \times 10^{-6}$ $\text{C/m}^2$ obtém-se $p_{\text{tot}} = P\mathcal{V} = %s$ $\text{nC}\cdot\text{m}$.`, areaCm2, thickCm, pMag, ansStr),
			physicsMeta{
				unit: "nC m", dimension: "I T L",
				signConvention: "momento de dipolo alinhado com a polarização uniforme P",
				coordinates:    "placa retangular de seção transversal A e espessura t",
				modelValidity:  "polarização uniforme em todo o corpo dielétrico neutro",
				limitingCase:   "carga ligada total Q_b,sup + Q_b,vol = 0 identicamente",
			},
			map[string]string{"A_cm2": strconv.Itoa(areaCm2), "t_cm": strconv.Itoa(thickCm), "P_uCm2": strconv.Itoa(pMag)},
		)
	}
}

func genDisplacementField(kp int) generator.Problem {
	switch kp {
	case 1:
		eKvm := randRange(10, 150)
		kappa10 := randRange(15, 95) // kappa = 1.5 to 9.5
		kappa := float64(kappa10) / 10.0
		// D in nC/m^2 = kappa * 8.854e-12 * (eKvm * 1e3) * 1e9 = kappa * 8.854 * eKvm
		dNcm2 := kappa * constEps0 * (float64(eKvm) * 1e3) * 1e9
		ansStr := fmt2(dNcm2)
		return makeProblem("diel_disp_linear", kp,
			fmt.Sprintf(`Dentro de um dielétrico linear isotrópico de constante dielétrica $\kappa = %s$, o campo elétrico macroscópico tem magnitude %d kV/m. Usando $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$, calcule a magnitude do campo de deslocamento elétrico $D$ em $\text{nC/m}^2$. Arredonde para 2 casas decimais.`, fmt1(kappa), eKvm),
			ansStr,
			fmt.Sprintf(`Em um dielétrico linear, $D = \kappa \varepsilon_0 E = (%s)(8.854 \times 10^{-12})(%d \times 10^3) = %s$ $\text{nC/m}^2$.`, fmt1(kappa), eKvm, ansStr),
			physicsMeta{
				unit: "nC/m^2", dimension: "I T L^-2",
				signConvention: "D é paralelo a E em um dielétrico linear isotrópico",
				coordinates:    "ponto de campo local dentro de dielétrico homogêneo",
				modelValidity:  "dielétrico linear isotrópico abaixo da saturação",
				limitingCase:   "D = eps_0 E no vácuo (kappa = 1)",
			},
			map[string]string{"kappa": fmt1(kappa), "E_kVm": strconv.Itoa(eKvm)},
		)
	case 2:
		eKvm := randRange(10, 150)
		chi10 := randRange(10, 95) // chi_e = 1.0 to 9.5
		chi := float64(chi10) / 10.0
		pNcm2 := chi * constEps0 * (float64(eKvm) * 1e3) * 1e9
		ansStr := fmt2(pNcm2)
		return makeProblem("diel_disp_susceptibility", kp,
			fmt.Sprintf(`Um dielétrico linear tem suscetibilidade elétrica $\chi_e = %s$ e está sob um campo elétrico macroscópico uniforme de magnitude %d kV/m. Usando $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$, calcule a magnitude da polarização induzida $P$ em $\text{nC/m}^2$. Arredonde para 2 casas decimais.`, fmt1(chi), eKvm),
			ansStr,
			fmt.Sprintf(`Aplicando $P = \varepsilon_0 \chi_e E = (8.854 \times 10^{-12})(%s)(%d \times 10^3)$ obtém-se $P = %s$ $\text{nC/m}^2$.`, fmt1(chi), eKvm, ansStr),
			physicsMeta{
				unit: "nC/m^2", dimension: "I T L^-2",
				signConvention: "a polarização induzida P se alinha com E para chi_e > 0",
				coordinates:    "campo uniforme no interior de dielétrico linear",
				modelValidity:  "resposta de dielétrico linear isotrópico",
				limitingCase:   "P -> 0 quando chi_e -> 0 (vácuo)",
			},
			map[string]string{"chi_e": fmt1(chi), "E_kVm": strconv.Itoa(eKvm)},
		)
	default:
		sigmaF := randRange(20, 250) // nC/m^2
		kappa10 := randRange(15, 95)
		kappa := float64(kappa10) / 10.0
		dMm := randRange(2, 15)
		// E = sigmaF*1e-9 / (kappa*eps0), V = E * dMm*1e-3
		volt := (float64(sigmaF) * 1e-9) / (kappa * constEps0) * (float64(dMm) * 1e-3)
		ansStr := fmt2(volt)
		return makeProblem("diel_disp_capacitor_v", kp,
			fmt.Sprintf(`Placas condutoras paralelas separadas por %d mm possuem densidade superficial de carga livre $\sigma_f = %d\text{ nC/m}^2$ e envolvem um dielétrico uniforme com $\kappa = %s$. Usando $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$, encontre a diferença de potencial entre as placas em volts. Arredonde para 2 casas decimais.`, dMm, sigmaF, fmt1(kappa)),
			ansStr,
			fmt.Sprintf(`A lei de Gauss para carga livre dá $D = \sigma_f = %d$ $\text{nC/m}^2$, então $E = D/(\kappa\varepsilon_0)$ e $\Delta V = E d = %s$ V.`, sigmaF, ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "diferença de potencial positiva da placa negativa para a positiva",
				coordinates:    "intervalo normal 1D de largura d entre placas paralelas grandes",
				modelValidity:  "simetria planar com dielétrico linear uniforme (rot P = 0)",
				limitingCase:   "reduz-se a sigma_f d / eps_0 no vácuo (kappa = 1)",
			},
			map[string]string{"d_mm": strconv.Itoa(dMm), "sigmaf_nCm2": strconv.Itoa(sigmaF), "kappa": fmt1(kappa)},
		)
	}
}

func genDielectricBoundary(kp int) generator.Problem {
	switch kp {
	case 1:
		k1 := randRange(1, 8)
		k2 := randRange(2, 12)
		if k2 == k1 {
			k2++
		}
		e1n := randRange(12, 180)
		e2n := float64(e1n*k1) / float64(k2)
		ansStr := fmt2(e2n)
		return makeProblem("diel_bc_normal", kp,
			fmt.Sprintf(`Um campo eletrostático atravessa uma interface plana e livre de cargas de um dielétrico 1 ($\kappa_1 = %d$) para um dielétrico 2 ($\kappa_2 = %d$). Se a componente normal no meio 1 é $E_{1\perp} = %d\text{ kV/m}$, encontre a componente normal $E_{2\perp}$ no meio 2 em kV/m. Arredonde para 2 casas decimais.`, k1, k2, e1n),
			ansStr,
			fmt.Sprintf(`Com $\sigma_f = 0$, $D_\perp$ é contínuo: $\kappa_2 E_{2\perp} = \kappa_1 E_{1\perp}$, resultando em $E_{2\perp} = (%d/%d)(%d) = %s$ kV/m.`, k1, k2, e1n, ansStr),
			physicsMeta{
				unit: "kV/m", dimension: "M L T^-3 I^-1",
				signConvention: "componente normal medida ao longo do vetor unitário normal do meio 1 para o meio 2",
				coordinates:    "coordenada normal à interface através da fronteira dielétrica plana",
				modelValidity:  "interface livre de cargas entre dielétricos lineares isotrópicos",
				limitingCase:   "E_2perp = E_1perp quando kappa_1 = kappa_2; E_2perp -> 0 quando kappa_2 -> infinito",
			},
			map[string]string{"k1": strconv.Itoa(k1), "k2": strconv.Itoa(k2), "E1n_kVm": strconv.Itoa(e1n)},
		)
	case 2:
		k1 := randRange(1, 7)
		k2 := randRange(2, 11)
		if k2 == k1 {
			k2++
		}
		e1n := randRange(10, 90)
		e1t := randRange(10, 90)
		e2n := float64(e1n*k1) / float64(k2)
		e2t := float64(e1t)
		e2 := math.Hypot(e2n, e2t)
		ansStr := fmt2(e2)
		return makeProblem("diel_bc_total_field", kp,
			fmt.Sprintf(`Em uma interface plana livre de cargas do meio 1 ($\kappa_1 = %d$) para o meio 2 ($\kappa_2 = %d$), o campo elétrico no meio 1 tem componente normal $E_{1\perp} = %d\text{ kV/m}$ e componente tangencial $E_{1\parallel} = %d\text{ kV/m}$. Calcule o módulo total do campo elétrico $E_2$ no meio 2 em kV/m. Arredonde para 2 casas decimais.`, k1, k2, e1n, e1t),
			ansStr,
			fmt.Sprintf(`As condições de contorno dão $E_{2\perp} = (\kappa_1/\kappa_2)E_{1\perp} = %s$ kV/m e $E_{2\parallel} = E_{1\parallel} = %d$ kV/m, então $E_2 = \sqrt{E_{2\perp}^2 + E_{2\parallel}^2} = %s$ kV/m.`, fmt2(e2n), e1t, ansStr),
			physicsMeta{
				unit: "kV/m", dimension: "M L T^-3 I^-1",
				signConvention: "módulo do campo positivo a partir de E_paralelo contínuo e D_perp contínuo",
				coordinates:    "componentes normal e tangencial em relação à interface plana",
				modelValidity:  "fronteira livre de cargas entre dielétricos lineares isotrópicos",
				limitingCase:   "E_2 = E_1 quando kappa_1 = kappa_2",
			},
			map[string]string{"k1": strconv.Itoa(k1), "k2": strconv.Itoa(k2), "E1n_kVm": strconv.Itoa(e1n), "E1t_kVm": strconv.Itoa(e1t)},
		)
	default:
		k1 := randRange(1, 6)
		k2 := randRange(2, 10)
		if k2 == k1 {
			k2++
		}
		th1 := randRange(12, 68)
		th2 := math.Atan(float64(k2)/float64(k1)*math.Tan(deg2rad(float64(th1)))) * 180.0 / math.Pi
		ansStr := fmt2(th2)
		return makeProblem("diel_bc_refraction", kp,
			fmt.Sprintf(`Linhas de campo eletrostático atravessam uma interface plana livre de cargas do meio 1 ($\kappa_1 = %d$) para o meio 2 ($\kappa_2 = %d$), encontrando a normal à interface em um ângulo $\theta_1 = %d\text{ graus}$ no meio 1. Encontre o ângulo $\theta_2$ em relação à normal no meio 2 em graus. Arredonde para 2 casas decimais.`, k1, k2, th1),
			ansStr,
			fmt.Sprintf(`De $\tan\theta_2 = (\kappa_2/\kappa_1)\tan\theta_1 = (%d/%d)\tan(%d^\circ)$, tomando a arco-tangente obtém-se $\theta_2 = %s$ graus.`, k2, k1, th1, ansStr),
			physicsMeta{
				unit: "deg", dimension: "1",
				signConvention: "ângulos medidos a partir da normal à interface em [0, 90) graus",
				coordinates:    "eixo normal à interface dielétrica plana",
				modelValidity:  "refração de campo estático com sigma_f = 0",
				limitingCase:   "theta_2 = theta_1 quando kappa_2 = kappa_1",
			},
			map[string]string{"k1": strconv.Itoa(k1), "k2": strconv.Itoa(k2), "theta1_deg": strconv.Itoa(th1)},
		)
	}
}

func genCurrentContinuity(kp int) generator.Problem {
	switch kp {
	case 1:
		jKAm2 := randRange(5, 95)
		areaMm2 := randRange(2, 60)
		theta := randRange(0, 60)
		// I = (jKAm2 * 1e3 A/m^2) * (areaMm2 * 1e-6 m^2) * cos(theta) = jKAm2 * areaMm2 * 1e-3 * cos(theta) A -> in mA it's jKAm2 * areaMm2 * cos(theta)
		iMa := float64(jKAm2*areaMm2) * math.Cos(deg2rad(float64(theta)))
		ansStr := fmt2(iMa)
		return makeProblem("diel_curr_flux", kp,
			fmt.Sprintf(`Uma densidade de corrente uniforme de módulo $J = %d\text{ kA/m}^2$ atravessa uma seção transversal plana de área %d $\text{mm}^2$ cuja normal faz um ângulo de %d graus com $\mathbf{J}$. Calcule a corrente elétrica total através da seção transversal em miliampères (mA). Arredonde para 2 casas decimais.`, jKAm2, areaMm2, theta),
			ansStr,
			fmt.Sprintf(`A corrente total é $I = J A \cos\theta = (%d \times 10^3\text{ A/m}^2)(%d \times 10^{-6}\text{ m}^2)\cos(%d^\circ) = %s$ mA.`, jKAm2, areaMm2, theta, ansStr),
			physicsMeta{
				unit: "mA", dimension: "I",
				signConvention: "corrente positiva ao longo do vetor unitário normal à área",
				coordinates:    "seção transversal plana inclinada por theta em relação a J",
				modelValidity:  "densidade de corrente macroscópica uniforme",
				limitingCase:   "I = J A em theta = 0; I = 0 em theta = 90 graus",
			},
			map[string]string{"J_kAm2": strconv.Itoa(jKAm2), "A_mm2": strconv.Itoa(areaMm2), "theta_deg": strconv.Itoa(theta)},
		)
	case 2:
		ax := randRange(2, 20)
		by := randNonZero(-20, 20)
		cz := randNonZero(-20, 20)
		x0 := randRange(1, 9)
		divJ := 2*ax*x0 + by + cz
		if divJ == 0 {
			by += 3
			divJ = 2*ax*x0 + by + cz
		}
		drhoDt := -divJ
		ansStr := strconv.Itoa(drhoDt)
		return makeProblem("diel_curr_continuity", kp,
			fmt.Sprintf(`Dentro de uma região de plasma, a densidade de corrente em $\text{A/m}^2$ é $\mathbf{J}(x, y, z) = %d x^2\,\hat{\mathbf{x}} + (%d) y\,\hat{\mathbf{y}} + (%d) z\,\hat{\mathbf{z}}$ (coordenadas em metros). Usando a equação da continuidade, encontre $\partial\rho/\partial t$ em $x = %d\text{ m}$ em $\text{C/(m}^3\cdot\text{s)}$. (insira um número exato)`, ax, by, cz, x0),
			ansStr,
			fmt.Sprintf(`Calculando $\nabla \cdot \mathbf{J} = 2(%d)(%d) + (%d) + (%d) = %d$ $\text{A/m}^3$, a continuidade da carga dá $\partial\rho/\partial t = -\nabla \cdot \mathbf{J} = %s$ $\text{C/(m}^3\cdot\text{s)}$.`, ax, x0, by, cz, divJ, ansStr),
			physicsMeta{
				unit: "C/(m^3 s)", dimension: "I L^-3",
				signConvention: "divergente positivo para fora diminui a densidade de carga local",
				coordinates:    "coordenadas cartesianas 3D em metros",
				modelValidity:  "conservação local exata da carga elétrica",
				limitingCase:   "regime estacionário partial rho / partial t = 0 exige div J = 0",
			},
			map[string]string{"ax": strconv.Itoa(ax), "by": strconv.Itoa(by), "cz": strconv.Itoa(cz), "x0": strconv.Itoa(x0)},
		)
	default:
		iIn := randRange(10, 95)
		iOut := randRange(10, 95)
		if iOut == iIn {
			iOut += 7
		}
		dtMs := randRange(2, 50)
		// dQ = (iIn - iOut) * dtMs * 1e-3 C -> in mC it is (iIn - iOut) * dtMs? Wait: i in mA, dt in s or i in A, dt in ms -> A * ms = mC!
		dqMc := (iIn - iOut) * dtMs
		ansStr := strconv.Itoa(dqMc)
		return makeProblem("diel_curr_charge_change", kp,
			fmt.Sprintf(`Um volume de controle fechado recebe uma corrente total de entrada estacionária de %d A através de uma face, enquanto uma corrente estacionária de %d A sai pelo restante da fronteira durante %d ms. Calcule a variação líquida da carga elétrica encerrada $\Delta Q_{\text{enc}}$ em milicoulombs (mC). (insira um número exato)`, iIn, iOut, dtMs),
			ansStr,
			fmt.Sprintf(`De $dQ_{\text{enc}}/dt = I_{\text{in}} - I_{\text{out}} = %d - %d = %d$ A, durante %d ms a carga encerrada varia em $\Delta Q_{\text{enc}} = (%d\text{ A})(%d\text{ ms}) = %s$ mC.`, iIn, iOut, iIn-iOut, dtMs, iIn-iOut, dtMs, ansStr),
			physicsMeta{
				unit: "mC", dimension: "I T",
				signConvention: "o fluxo líquido de entrada aumenta a carga envolvida; o fluxo líquido de saída a diminui",
				coordinates:    "volume de controle fechado com fronteira de normal externa",
				modelValidity:  "lei integral de conservação da carga",
				limitingCase:   "Delta Q = 0 em regime estacionário quando I_in = I_out",
			},
			map[string]string{"Iin_A": strconv.Itoa(iIn), "Iout_A": strconv.Itoa(iOut), "dt_ms": strconv.Itoa(dtMs)},
		)
	}
}

func genOhmsLaw(kp int) generator.Problem {
	switch kp {
	case 1:
		rho10 := randRange(12, 95) // rho = (rho10/10) * 1e-6 ohm*m
		rho := float64(rho10) / 10.0
		length := randRange(2, 35)
		areaMm2 := randRange(2, 40) // 1e-6 m^2 -> 1e-6 cancels!
		res := rho * float64(length) / float64(areaMm2)
		ansStr := fmt2(res)
		return makeProblem("diel_ohm_wire_res", kp,
			fmt.Sprintf(`Um fio uniforme de liga com resistividade $%s \times 10^{-6}\,\Omega\cdot\text{m}$ tem comprimento %d m e área de seção transversal %d $\text{mm}^2$. Calcule sua resistência elétrica em ohms ($\Omega$). Arredonde para 2 casas decimais.`, fmt1(rho), length, areaMm2),
			ansStr,
			fmt.Sprintf(`Converter a área para %d $\times 10^{-6}$ $\text{m}^2$ cancela o $10^{-6}$, resultando em $R = \rho_e L / A = (%s)(%d) / %d = %s$ $\Omega$.`, areaMm2, fmt1(rho), length, areaMm2, ansStr),
			physicsMeta{
				unit: "ohm", dimension: "M L^2 T^-3 I^-2",
				signConvention: "a resistência elétrica é estritamente positiva",
				coordinates:    "condutor cilíndrico uniforme de comprimento L e área A",
				modelValidity:  "metal ôhmico isotrópico a temperatura constante",
				limitingCase:   "R escala linearmente com L e inversamente com A",
			},
			map[string]string{"rho_uOhmM": fmt1(rho), "L_m": strconv.Itoa(length), "A_mm2": strconv.Itoa(areaMm2)},
		)
	case 2:
		sigmaMs := randRange(2, 65) // MS/m = 1e6 S/m
		eMvm := randRange(10, 150)  // mV/m = 1e-3 V/m
		// J = sigma * E = sigmaMs * 1e6 * eMvm * 1e-3 = sigmaMs * eMvm * 1e3 A/m^2 = sigmaMs * eMvm kA/m^2
		jKam2 := sigmaMs * eMvm
		ansStr := strconv.Itoa(jKam2)
		return makeProblem("diel_ohm_micro", kp,
			fmt.Sprintf(`Um condutor metálico de condutividade $\sigma = %d\text{ MS/m}$ conduz corrente estacionária impulsionada por um campo elétrico interno uniforme de %d mV/m. Calcule o módulo da densidade de corrente $J$ em $\text{kA/m}^2$. (insira um número exato)`, sigmaMs, eMvm),
			ansStr,
			fmt.Sprintf(`A lei de Ohm microscópica dá $J = \sigma E = (%d \times 10^6\text{ S/m})(%d \times 10^{-3}\text{ V/m}) = %s$ $\text{kA/m}^2$.`, sigmaMs, eMvm, ansStr),
			physicsMeta{
				unit: "kA/m^2", dimension: "I L^-2",
				signConvention: "a densidade de corrente J é paralela ao campo elétrico indutor E",
				coordinates:    "campo uniforme no interior de condutor ôhmico",
				modelValidity:  "condução ôhmica de Drude linear a temperatura constante",
				limitingCase:   "J -> 0 quando E -> 0",
			},
			map[string]string{"sigma_MSm": strconv.Itoa(sigmaMs), "E_mVm": strconv.Itoa(eMvm)},
		)
	default:
		volt := randRange(12, 120)
		res := randRange(3, 60)
		timeS := randRange(5, 45)
		energy := float64(volt*volt) / float64(res) * float64(timeS)
		ansStr := fmt2(energy)
		return makeProblem("diel_ohm_joule", kp,
			fmt.Sprintf(`Um resistor de aquecimento de %d $\Omega$ opera sob uma fonte CC estacionária de %d V por %d s. Calcule a energia térmica total dissipada por efeito Joule em joules. Arredonde para 2 casas decimais.`, res, volt, timeS),
			ansStr,
			fmt.Sprintf(`A potência é $P = V^2 / R = %d^2 / %d$ W, então em %d s a energia dissipada é $W = P t = %s$ J.`, volt, res, timeS, ansStr),
			physicsMeta{
				unit: "J", dimension: "M L^2 T^-2",
				signConvention: "a energia térmica dissipada é estritamente positiva",
				coordinates:    "elemento resistivo passivo de dois terminais",
				modelValidity:  "resistência ôhmica estacionária com deriva de temperatura desprezível",
				limitingCase:   "W -> 0 quando R -> infinito (circuito aberto)",
			},
			map[string]string{"R_ohm": strconv.Itoa(res), "V_V": strconv.Itoa(volt), "t_s": strconv.Itoa(timeS)},
		)
	}
}

func genKirchhoffLaws(kp int) generator.Problem {
	switch kp {
	case 1:
		i1 := randRange(5, 65)
		i2 := randRange(5, 65)
		i3 := randRange(2, 55)
		i4 := i1 + i2 - i3
		if i4 == 0 {
			i1 += 4
			i4 = i1 + i2 - i3
		}
		ansStr := strconv.Itoa(i4)
		return makeProblem("diel_kcl_junction", kp,
			fmt.Sprintf(`Quatro fios se encontram em uma junção de circuito. As correntes $I_1 = %d\text{ mA}$ e $I_2 = %d\text{ mA}$ entram na junção, enquanto $I_3 = %d\text{ mA}$ sai da junção. Tomando a corrente que sai como positiva para o quarto ramo, calcule a corrente $I_4$ que sai da junção em mA. (insira um número exato)`, i1, i2, i3),
			ansStr,
			fmt.Sprintf(`Pela lei dos nós de Kirchhoff $\sum I_{\text{in}} = \sum I_{\text{out}}$, temos $%d + %d = %d + I_4$, resultando em $I_4 = %s$ mA.`, i1, i2, i3, ansStr),
			physicsMeta{
				unit: "mA", dimension: "I",
				signConvention: "I_4 positivo sai do nó; valor negativo indica fluxo entrando no nó",
				coordinates:    "nó de circuito concentrado",
				modelValidity:  "conservação de carga estacionária em um nó com capacitância parasita desprezível",
				limitingCase:   "reduz-se a I_4 = I_1 + I_2 quando I_3 = 0",
			},
			map[string]string{"I1_mA": strconv.Itoa(i1), "I2_mA": strconv.Itoa(i2), "I3_mA": strconv.Itoa(i3)},
		)
	case 2:
		emf := randRange(12, 96)
		rInt := randRange(1, 8)
		rLoad := randRange(4, 45)
		vTerm := float64(emf*rLoad) / float64(rLoad+rInt)
		ansStr := fmt2(vTerm)
		return makeProblem("diel_kvl_terminal", kp,
			fmt.Sprintf(`Uma bateria CC com força eletromotriz $\mathcal{E} = %d\text{ V}$ e resistência interna $r = %d\,\Omega$ alimenta um resistor de carga externo $R = %d\,\Omega$ em um único circuito fechado. Calcule a tensão terminal $V_{\text{term}}$ da bateria em volts. Arredonde para 2 casas decimais.`, emf, rInt, rLoad),
			ansStr,
			fmt.Sprintf(`A corrente no circuito é $I = \mathcal{E}/(R + r) = %d / (%d + %d)$ A. A tensão terminal é $V_{\text{term}} = \mathcal{E} - I r = \mathcal{E} R / (R + r) = %s$ V.`, emf, rLoad, rInt, ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "a tensão terminal é igual ao potencial do terminal positivo menos o do terminal negativo",
				coordinates:    "único circuito CC fechado",
				modelValidity:  "circuito resistivo concentrado em regime estacionário",
				limitingCase:   "V_term -> E quando R -> infinito; V_term -> 0 quando R -> 0",
			},
			map[string]string{"E_V": strconv.Itoa(emf), "r_ohm": strconv.Itoa(rInt), "R_ohm": strconv.Itoa(rLoad)},
		)
	default:
		// Two-loop circuit: left branch (E1, R1), right branch (E2, R2), shared center R3. Both positive terminals at top node.
		// Node voltage V_top satisfies (V_top - E1)/R1 + (V_top - E2)/R2 + V_top/R3 = 0
		// V_top = (E1/R1 + E2/R2) / (1/R1 + 1/R2 + 1/R3), I3 = V_top / R3.
		e1 := randRange(10, 60)
		e2 := randRange(4, 48)
		r1 := randRange(2, 16)
		r2 := randRange(2, 16)
		r3 := randRange(2, 16)
		vTop := (float64(e1)/float64(r1) + float64(e2)/float64(r2)) / (1.0/float64(r1) + 1.0/float64(r2) + 1.0/float64(r3))
		i3 := vTop / float64(r3)
		ansStr := fmt2(i3)
		return makeProblem("diel_kvl_two_loop", kp,
			fmt.Sprintf(`Um circuito CC de duas malhas compartilha um resistor central $R_3 = %d\,\Omega$ entre um nó superior e um nó inferior aterrado. O ramo esquerdo conecta a bateria $\mathcal{E}_1 = %d\text{ V}$ (terminal positivo para cima) em série com $R_1 = %d\,\Omega$; o ramo direito conecta a bateria $\mathcal{E}_2 = %d\text{ V}$ (terminal positivo para cima) em série com $R_2 = %d\,\Omega$. Calcule a corrente descendente $I_3$ através de $R_3$ em ampères. Arredonde para 2 casas decimais.`, r3, e1, r1, e2, r2),
			ansStr,
			fmt.Sprintf(`Aplicando a LCK no nó superior de tensão $V_{\text{top}}$ obtém-se $(V_{\text{top}} - %d)/%d + (V_{\text{top}} - %d)/%d + V_{\text{top}}/%d = 0$, resultando em $V_{\text{top}} = %s$ V e $I_3 = V_{\text{top}}/R_3 = %s$ A.`, e1, r1, e2, r2, r3, fmt2(vTop), ansStr),
			physicsMeta{
				unit: "A", dimension: "I",
				signConvention: "I_3 positivo flui para baixo do nó superior para o nó inferior aterrado",
				coordinates:    "rede planar de duas malhas com nó inferior de referência aterrado",
				modelValidity:  "rede CC linear concentrada obedecendo à LCK e à LTK",
				limitingCase:   "reduz-se a uma única malha quando R_2 -> infinito",
			},
			map[string]string{"R3_ohm": strconv.Itoa(r3), "E1_V": strconv.Itoa(e1), "R1_ohm": strconv.Itoa(r1), "E2_V": strconv.Itoa(e2), "R2_ohm": strconv.Itoa(r2)},
		)
	}
}

func genRCTransients(kp int) generator.Problem {
	switch kp {
	case 1:
		rKohm := randRange(2, 65)
		cUf := randRange(5, 95)
		// tau = (rKohm * 1e3) * (cUf * 1e-6) = rKohm * cUf * 1e-3 s = rKohm * cUf ms
		tauMs := rKohm * cUf
		ansStr := strconv.Itoa(tauMs)
		return makeProblem("diel_rc_tau", kp,
			fmt.Sprintf(`Um circuito de carga $RC$ em série combina um resistor de %d $\text{k}\Omega$ com um capacitor de %d $\mu\text{F}$. Calcule sua constante de tempo $\tau$ em milissegundos (ms). (insira um número exato)`, rKohm, cUf),
			ansStr,
			fmt.Sprintf(`A constante de tempo $RC$ é $\tau = R C = (%d \times 10^3\,\Omega)(%d \times 10^{-6}\text{ F}) = %s$ ms.`, rKohm, cUf, ansStr),
			physicsMeta{
				unit: "ms", dimension: "T",
				signConvention: "constante de tempo tau > 0",
				coordinates:    "domínio do tempo t >= 0 após o fechamento da chave",
				modelValidity:  "circuito RC em série ideal concentrado com indutância desprezível",
				limitingCase:   "tau -> 0 quando R -> 0 (idealização instantânea)",
			},
			map[string]string{"R_kohm": strconv.Itoa(rKohm), "C_uF": strconv.Itoa(cUf)},
		)
	case 2:
		emf := randRange(12, 120)
		tauMs := randRange(10, 120)
		tMs := randRange(5, 180)
		vc := float64(emf) * (1.0 - math.Exp(-float64(tMs)/float64(tauMs)))
		ansStr := fmt2(vc)
		return makeProblem("diel_rc_charging", kp,
			fmt.Sprintf(`Um capacitor inicialmente descarregado em um circuito $RC$ em série com constante de tempo $\tau = %d\text{ ms}$ é conectado em $t = 0$ a uma fonte CC de %d V. Calcule a tensão no capacitor $V_C(t)$ em $t = %d\text{ ms}$ em volts. Arredonde para 2 casas decimais.`, tauMs, emf, tMs),
			ansStr,
			fmt.Sprintf(`Durante o carregamento, $V_C(t) = \mathcal{E}(1 - e^{-t/\tau}) = %d(1 - e^{-%d/%d}) = %s$ V.`, emf, tMs, tauMs, ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "V_C(0) = 0 crescendo monotonicamente em direção a +E",
				coordinates:    "tempo decorrido t >= 0 desde o fechamento da chave",
				modelValidity:  "circuito RC em série linear e invariante no tempo",
				limitingCase:   "V_C(0) = 0; V_C(t) -> E quando t/tau -> infinito",
			},
			map[string]string{"tau_ms": strconv.Itoa(tauMs), "E_V": strconv.Itoa(emf), "t_ms": strconv.Itoa(tMs)},
		)
	default:
		rKohm := randRange(2, 55)
		cUf := randRange(4, 85)
		tHalf := float64(rKohm*cUf) * math.Ln2
		ansStr := fmt2(tHalf)
		return makeProblem("diel_rc_halftime", kp,
			fmt.Sprintf(`Um capacitor carregado de %d $\mu\text{F}$ descarrega através de um resistor de %d $\text{k}\Omega$. Calcule o tempo de meia-vida $t_{1/2}$ necessário para a tensão no capacitor cair à metade de seu valor inicial em milissegundos (ms). Arredonde para 2 casas decimais.`, cUf, rKohm),
			ansStr,
			fmt.Sprintf(`Fazendo $e^{-t_{1/2}/\tau} = 1/2$ com $\tau = RC = %d$ ms obtém-se $t_{1/2} = \tau \ln 2 = (%d)\ln 2 = %s$ ms.`, rKohm*cUf, rKohm*cUf, ansStr),
			physicsMeta{
				unit: "ms", dimension: "T",
				signConvention: "tempo de meia-vida de decaimento positivo",
				coordinates:    "domínio do tempo de descarga t >= 0",
				modelValidity:  "descarga RC exponencial sem fonte",
				limitingCase:   "independente da tensão inicial V_0 devido à linearidade",
			},
			map[string]string{"C_uF": strconv.Itoa(cUf), "R_kohm": strconv.Itoa(rKohm)},
		)
	}
}

func genRLCOscillations(kp int) generator.Problem {
	switch kp {
	case 1:
		lMh := randRange(4, 95)
		cUf := randRange(2, 85)
		// omega_0 = 1/sqrt(lMh*1e-3 * cUf*1e-6) = 1/sqrt(lMh*cUf * 1e-9)
		w0 := 1.0 / math.Sqrt(float64(lMh)*1e-3*float64(cUf)*1e-6)
		ansStr := fmt2(w0)
		return makeProblem("diel_rlc_omega0", kp,
			fmt.Sprintf(`Um circuito $LC$ ideal sem perdas tem indutância $L = %d\text{ mH}$ e capacitância $C = %d\,\mu\text{F}$. Calcule sua frequência angular de oscilação natural $\omega_0$ em rad/s. Arredonde para 2 casas decimais.`, lMh, cUf),
			ansStr,
			fmt.Sprintf(`Aplicando $\omega_0 = 1/\sqrt{LC}$ com $L = %d \times 10^{-3}$ H e $C = %d \times 10^{-6}$ F obtém-se $\omega_0 = %s$ rad/s.`, lMh, cUf, ansStr),
			physicsMeta{
				unit: "rad/s", dimension: "T^-1",
				signConvention: "frequência angular positiva",
				coordinates:    "oscilador LC em série no domínio do tempo",
				modelValidity:  "malha LC ideal com resistência nula",
				limitingCase:   "omega_0 diminui à medida que L ou C aumentam",
			},
			map[string]string{"L_mH": strconv.Itoa(lMh), "C_uF": strconv.Itoa(cUf)},
		)
	case 2:
		lMh := randRange(5, 95)
		cUf := randRange(2, 85)
		rc := 2.0 * math.Sqrt((float64(lMh)*1e-3)/(float64(cUf)*1e-6))
		ansStr := fmt2(rc)
		return makeProblem("diel_rlc_rcrit", kp,
			fmt.Sprintf(`Um circuito $RLC$ em série contém $L = %d\text{ mH}$ e $C = %d\,\mu\text{F}$. Calcule a resistência crítica $R_c$ que produz amortecimento crítico em ohms ($\Omega$). Arredonde para 2 casas decimais.`, lMh, cUf),
			ansStr,
			fmt.Sprintf(`O amortecimento crítico ocorre quando $\gamma = \omega_0$, resultando em $R_c = 2\sqrt{L/C} = 2\sqrt{(%d \times 10^{-3})/(%d \times 10^{-6})} = %s$ $\Omega$.`, lMh, cUf, ansStr),
			physicsMeta{
				unit: "ohm", dimension: "M L^2 T^-3 I^-2",
				signConvention: "resistência limiar positiva que separa os regimes subamortecido e superamortecido",
				coordinates:    "resposta transitória de RLC em série",
				modelValidity:  "circuito RLC série linear concentrado",
				limitingCase:   "R < R_c subamortecido; R > R_c superamortecido",
			},
			map[string]string{"L_mH": strconv.Itoa(lMh), "C_uF": strconv.Itoa(cUf)},
		)
	default:
		lMh := randRange(10, 80)
		cUf := randRange(2, 40)
		w0 := 1.0 / math.Sqrt(float64(lMh)*1e-3*float64(cUf)*1e-6)
		rCrit := 2.0 * math.Sqrt((float64(lMh)*1e-3)/(float64(cUf)*1e-6))
		// choose R strictly below 0.8 * rCrit so clearly underdamped
		maxR := int(0.8 * rCrit)
		if maxR < 5 {
			maxR = 5
		}
		res := randRange(2, maxR)
		gamma := float64(res) / (2.0 * float64(lMh) * 1e-3)
		wd := math.Sqrt(w0*w0 - gamma*gamma)
		ansStr := fmt2(wd)
		return makeProblem("diel_rlc_omegad", kp,
			fmt.Sprintf(`Um circuito $RLC$ série subamortecido tem $L = %d\text{ mH}$, $C = %d\,\mu\text{F}$ e $R = %d\,\Omega$. Calcule sua frequência angular de oscilação amortecida $\omega_d$ em rad/s. Arredonde para 2 casas decimais.`, lMh, cUf, res),
			ansStr,
			fmt.Sprintf(`Com $\omega_0 = 1/\sqrt{LC} = %s$ rad/s e $\gamma = R/(2L) = %s$ $\text{s}^{-1}$, a frequência amortecida é $\omega_d = \sqrt{\omega_0^2 - \gamma^2} = %s$ rad/s.`, fmt2(w0), fmt2(gamma), ansStr),
			physicsMeta{
				unit: "rad/s", dimension: "T^-1",
				signConvention: "frequência angular amortecida positiva para R < R_c",
				coordinates:    "oscilação RLC série subamortecida",
				modelValidity:  "circuito RLC série linear concentrado com R < 2 sqrt(L/C)",
				limitingCase:   "omega_d -> omega_0 quando R -> 0; omega_d -> 0 quando R -> R_c",
			},
			map[string]string{"L_mH": strconv.Itoa(lMh), "C_uF": strconv.Itoa(cUf), "R_ohm": strconv.Itoa(res)},
		)
	}
}

func genACImpedance(kp int) generator.Problem {
	switch kp {
	case 1:
		omega := randRange(100, 950)
		lMh := randRange(10, 120)
		cUf := randRange(10, 120)
		xl := float64(omega) * (float64(lMh) * 1e-3)
		xc := 1.0 / (float64(omega) * (float64(cUf) * 1e-6))
		netX := xl - xc
		ansStr := fmt2(netX)
		return makeProblem("diel_ac_reactance", kp,
			fmt.Sprintf(`Um ramo em série com $L = %d\text{ mH}$ e $C = %d\,\mu\text{F}$ é alimentado por uma fonte CA senoidal com frequência angular $\omega = %d\text{ rad/s}$. Calcule a reatância líquida com sinal $X = X_L - X_C$ em ohms ($\Omega$). Arredonde para 2 casas decimais.`, lMh, cUf, omega),
			ansStr,
			fmt.Sprintf(`A reatância indutiva é $X_L = \omega L = %s$ $\Omega$ e a reatância capacitiva é $X_C = 1/(\omega C) = %s$ $\Omega$, então $X = X_L - X_C = %s$ $\Omega$.`, fmt2(xl), fmt2(xc), ansStr),
			physicsMeta{
				unit: "ohm", dimension: "M L^2 T^-3 I^-2",
				signConvention: "X positivo é indutivo (tensão adiantada); X negativo é capacitivo (corrente adiantada)",
				coordinates:    "domínio fasorial em frequência com Z = R + j(X_L - X_C)",
				modelValidity:  "circuito CA linear senoidal em regime permanente",
				limitingCase:   "X = 0 na ressonância série omega = 1/sqrt(LC)",
			},
			map[string]string{"L_mH": strconv.Itoa(lMh), "C_uF": strconv.Itoa(cUf), "omega_rads": strconv.Itoa(omega)},
		)
	case 2:
		res := randRange(10, 95)
		xl := randRange(10, 120)
		xc := randRange(10, 120)
		vRms := randRange(20, 240)
		zMag := math.Hypot(float64(res), float64(xl-xc))
		iRms := float64(vRms) / zMag
		ansStr := fmt2(iRms)
		return makeProblem("diel_ac_irms", kp,
			fmt.Sprintf(`Um circuito $RLC$ série com $R = %d\,\Omega$, $X_L = %d\,\Omega$ e $X_C = %d\,\Omega$ é conectado a uma fonte CA com $V_{\text{rms}} = %d\text{ V}$. Calcule a corrente RMS em regime permanente $I_{\text{rms}}$ em ampères. Arredonde para 2 casas decimais.`, res, xl, xc, vRms),
			ansStr,
			fmt.Sprintf(`O módulo da impedância é $|Z| = \sqrt{%d^2 + (%d - %d)^2} = %s$ $\Omega$, então $I_{\text{rms}} = V_{\text{rms}}/|Z| = %d / %s = %s$ A.`, res, xl, xc, fmt2(zMag), vRms, fmt2(zMag), ansStr),
			physicsMeta{
				unit: "A", dimension: "I",
				signConvention: "módulo da corrente RMS positivo",
				coordinates:    "domínio fasorial CA em regime permanente",
				modelValidity:  "circuito RLC série linear de frequência única",
				limitingCase:   "I_rms atinge o máximo em V_rms/R quando X_L = X_C",
			},
			map[string]string{"R_ohm": strconv.Itoa(res), "XL_ohm": strconv.Itoa(xl), "XC_ohm": strconv.Itoa(xc), "Vrms_V": strconv.Itoa(vRms)},
		)
	default:
		res := randRange(10, 90)
		netX := randRange(5, 95)
		vRms := randRange(25, 220)
		zSq := float64(res*res + netX*netX)
		pAvg := float64(vRms*vRms) * float64(res) / zSq
		ansStr := fmt2(pAvg)
		return makeProblem("diel_ac_power", kp,
			fmt.Sprintf(`Uma carga CA de impedância complexa $Z = (%d + j\,%d)\,\Omega$ é alimentada por uma fonte senoidal de %d V (RMS). Calcule a potência real média no tempo $P_{\text{avg}}$ dissipada em watts. Arredonde para 2 casas decimais.`, res, netX, vRms),
			ansStr,
			fmt.Sprintf(`Com $|Z|^2 = %d^2 + %d^2 = %d$ $\Omega^2$, a potência média é $P_{\text{avg}} = I_{\text{rms}}^2 R = V_{\text{rms}}^2 R / |Z|^2 = %s$ W.`, res, netX, res*res+netX*netX, ansStr),
			physicsMeta{
				unit: "W", dimension: "M L^2 T^-3",
				signConvention: "potência média real dissipada na parte resistiva R >= 0",
				coordinates:    "impedância fasorial Z = R + j X",
				modelValidity:  "carga CA linear senoidal em regime permanente",
				limitingCase:   "P_avg = V_rms^2/R quando X = 0; P_avg = 0 para carga puramente reativa R = 0",
			},
			map[string]string{"R_ohm": strconv.Itoa(res), "X_ohm": strconv.Itoa(netX), "Vrms_V": strconv.Itoa(vRms)},
		)
	}
}
