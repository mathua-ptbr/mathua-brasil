package electromagnetism

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func wavesRelativityConcepts() []emGen {
	return []emGen{
		{id: "em.wave.wave_equation", label: "Equação de onda eletromagnética no vácuo", gen: genWaveEquation},
		{id: "em.wave.plane_polarization", label: "Ondas eletromagnéticas planas e polarização", gen: genPlanePolarization},
		{id: "em.wave.fresnel_reflection", label: "Reflexão, refração e equações de Fresnel", gen: genFresnelReflection},
		{id: "em.wave.conductors_skin", label: "Ondas eletromagnéticas em condutores e profundidade pelicular", gen: genConductorsSkin},
		{id: "em.wave.waveguides", label: "Guias de onda retangulares e frequências de corte", gen: genWaveguides},
		{id: "em.wave.resonant_cavities", label: "Cavidades ressonantes eletromagnéticas e fator de qualidade", gen: genResonantCavities},
		{id: "em.wave.retarded_potentials", label: "Potenciais retardados e propagação causal", gen: genRetardedPotentials},
		{id: "em.wave.dipole_radiation", label: "Radiação de dipolo elétrico e fórmula de Larmor", gen: genDipoleRadiation},
		{id: "em.wave.field_tensor", label: "Tensor relativístico do campo eletromagnético", gen: genFieldTensor},
		{id: "em.wave.covariant_maxwell", label: "Equações de Maxwell covariantes e invariantes de campo", gen: genCovariantMaxwell},
	}
}

func genWaveEquation(kp int) generator.Problem {
	switch kp {
	case 1:
		f10 := randRange(150, 9950) // 15.0 to 995.0 MHz -> 9,801 distinct values!
		freq := float64(f10) / 10.0
		lamCm := (constC / (freq * 1e6)) * 100.0
		ansStr := fmt2(lamCm)
		return makeProblem("wave_eq_lambda", kp,
			fmt.Sprintf(`Uma onda eletromagnética se propaga no vácuo com frequência %s MHz. Usando $c = 3 \times 10^8\text{ m/s}$, calcule seu comprimento de onda no vácuo $\lambda$ em centímetros (cm). Arredonde para 2 casas decimais.`, fmt1(freq)),
			ansStr,
			fmt.Sprintf(`De $c = \lambda f$, o comprimento de onda é $\lambda = (3 \times 10^8\text{ m/s}) / (%s \times 10^6\text{ Hz}) = %s$ cm.`, fmt1(freq), ansStr),
			physicsMeta{
				unit: "cm", dimension: "L",
				signConvention: "comprimento de onda espacial positivo",
				coordinates:    "propagação 1D em vácuo homogêneo",
				modelValidity:  "equação de onda eletromagnética no vácuo não dispersivo",
				limitingCase:   "lambda escala inversamente com a frequência f",
			},
			map[string]string{"f_MHz": fmt1(freq)},
		)
	case 2:
		lam0Nm := randRange(380, 950)
		kappa100 := randRange(144, 625) // kappa = 1.44 to 6.25 -> n = 1.2 to 2.5
		kappa := float64(kappa100) / 100.0
		nIdx := math.Sqrt(kappa)
		lamMed := float64(lam0Nm) / nIdx
		ansStr := fmt2(lamMed)
		return makeProblem("wave_eq_medium_lambda", kp,
			fmt.Sprintf(`Luz monocromática com comprimento de onda no vácuo de %d nm entra em um dielétrico sem perdas e não magnético ($\mu_r = 1$) cuja permissividade relativa óptica é $\kappa = %s$. Calcule o comprimento de onda da luz dentro do dielétrico em nanômetros (nm). Arredonde para 2 casas decimais.`, lam0Nm, fmt2(kappa)),
			ansStr,
			fmt.Sprintf(`O índice de refração é $n = \sqrt{\kappa} = \sqrt{%s} = %s$. A frequência fixa, $\lambda_{\text{med}} = \lambda_0 / n = %d / %s = %s$ nm.`, fmt2(kappa), fmt2(nIdx), lam0Nm, fmt2(nIdx), ansStr),
			physicsMeta{
				unit: "nm", dimension: "L",
				signConvention: "comprimento de onda comprimido positivo no meio",
				coordinates:    "propagação através da interface vácuo-dielétrico",
				modelValidity:  "dielétrico transparente linear não magnético em frequência óptica",
				limitingCase:   "lambda_med -> lambda_0 no vácuo (kappa = 1)",
			},
			map[string]string{"lambda0_nm": strconv.Itoa(lam0Nm), "kappa": fmt2(kappa)},
		)
	default:
		e010 := randRange(15, 950) // 1.5 to 95.0 V/m
		e0 := float64(e010) / 10.0
		n100 := randRange(100, 260) // 1.00 to 2.60
		nIdx := float64(n100) / 100.0
		// B0 in nT = (n * E0 / c) * 1e9
		b0Nt := (nIdx * e0 / constC) * 1e9
		ansStr := fmt2(b0Nt)
		return makeProblem("wave_eq_eb_ratio", kp,
			fmt.Sprintf(`Uma onda eletromagnética plana se propaga através de um meio transparente não magnético de índice de refração $n = %s$ com amplitude de campo elétrico de pico $E_0 = %s\text{ V/m}$. Usando $c = 3 \times 10^8\text{ m/s}$, calcule a amplitude de campo magnético de pico $B_0$ em nanoteslas (nT). Arredonde para 2 casas decimais.`, fmt2(nIdx), fmt1(e0)),
			ansStr,
			fmt.Sprintf(`Em um dielétrico de velocidade de onda $v = c/n$, $B_0 = E_0 / v = n E_0 / c = (%s)(%s) / (3 \times 10^8) = %s$ nT.`, fmt2(nIdx), fmt1(e0), ansStr),
			physicsMeta{
				unit: "nT", dimension: "M T^-2 I^-1",
				signConvention: "B_0 = n E_0 / c em fase com E_0 e perpendicular a k e E",
				coordinates:    "triedro de onda plana transversal (E, B, k-chapéu)",
				modelValidity:  "dielétrico linear não magnético sem perdas",
				limitingCase:   "reduz-se a B_0 = E_0 / c no vácuo (n = 1)",
			},
			map[string]string{"n": fmt2(nIdx), "E0_Vm": fmt1(e0)},
		)
	}
}

func genPlanePolarization(kp int) generator.Problem {
	switch kp {
	case 1:
		k10 := randRange(15, 250) // 1.5 to 25.0 rad/m
		kVal := float64(k10) / 10.0
		w10 := randRange(20, 650) // omega in 10^8 rad/s -> 2.0 to 65.0 x 10^8 rad/s
		wVal := float64(w10) / 10.0
		// v_p in 10^8 m/s = wVal / kVal
		vp8 := wVal / kVal
		ansStr := fmt2(vp8)
		return makeProblem("wave_pol_phase_speed", kp,
			fmt.Sprintf(`Uma onda plana monocromática em um dielétrico tem fase $\phi(z, t) = %s z - (%s \times 10^8) t$ (com $z$ em metros e $t$ em segundos). Calcule sua velocidade de fase $v_p$ em unidades de $10^8\text{ m/s}$. Arredonde para 2 casas decimais.`, fmt1(kVal), fmt1(wVal)),
			ansStr,
			fmt.Sprintf(`Com número de onda $k = %s$ rad/m e frequência angular $\omega = %s \times 10^8$ rad/s, a velocidade de fase é $v_p = \omega / k = %s \times 10^8$ m/s.`, fmt1(kVal), fmt1(wVal), ansStr),
			physicsMeta{
				unit: "10^8 m/s", dimension: "L T^-1",
				signConvention: "fase kz - omega t se propaga na direção +z",
				coordinates:    "coordenada de propagação 1D z e tempo t",
				modelValidity:  "onda plana monocromática em meio linear isotrópico",
				limitingCase:   "v_p = c quando omega/k = 3 x 10^8 m/s",
			},
			map[string]string{"k_radm": fmt1(kVal), "omega_1e8": fmt1(wVal)},
		)
	case 2:
		i0 := randRange(20, 280)
		th1 := randRange(12, 75)
		th2 := randRange(12, 75)
		// Unpolarized light -> polarizer 1 (1/2) -> polarizer 2 at relative angle th1 -> polarizer 3 at relative angle th2
		iOut := 0.5 * float64(i0) * math.Pow(math.Cos(deg2rad(float64(th1))), 2) * math.Pow(math.Cos(deg2rad(float64(th2))), 2)
		ansStr := fmt2(iOut)
		return makeProblem("wave_pol_malus", kp,
			fmt.Sprintf(`Luz não polarizada de intensidade %d $\text{W/m}^2$ passa sequencialmente por três polarizadores lineares ideais. O eixo do segundo polarizador está girado %d graus em relação ao primeiro, e o eixo do terceiro polarizador está girado mais %d graus em relação ao segundo. Calcule a intensidade transmitida final em $\text{W/m}^2$. Arredonde para 2 casas decimais.`, i0, th1, th2),
			ansStr,
			fmt.Sprintf(`O primeiro polarizador reduz a luz não polarizada à metade, para %s $\text{W/m}^2$. Aplicando a lei de Malus duas vezes, obtém-se $I = \frac{1}{2}(%d)\cos^2(%d^\circ)\cos^2(%d^\circ) = %s$ $\text{W/m}^2$.`, fmt2(0.5*float64(i0)), i0, th1, th2, ansStr),
			physicsMeta{
				unit: "W/m^2", dimension: "M T^-3",
				signConvention: "irradiância óptica transmitida não negativa",
				coordinates:    "ângulos relativos de transmissão dos polarizadores no plano transversal",
				modelValidity:  "polarizadores lineares ideais sem perdas em sequência",
				limitingCase:   "I = 0 se qualquer par adjacente estiver cruzado a 90 graus",
			},
			map[string]string{"I0_Wm2": strconv.Itoa(i0), "theta1_deg": strconv.Itoa(th1), "theta2_deg": strconv.Itoa(th2)},
		)
	default:
		ex := randRange(15, 220)
		ey := randRange(15, 220)
		// Superposed orthogonal modes with phase shift 90 deg (elliptical/circular): total time-averaged intensity I = (Ex^2 + Ey^2) / (2 * Z0)
		iTot := float64(ex*ex+ey*ey) / (2.0 * constZ0)
		ansStr := fmt2(iTot)
		return makeProblem("wave_pol_elliptical_intensity", kp,
			fmt.Sprintf(`Uma onda plana elipticamente polarizada no vácuo tem amplitudes de campo elétrico ortogonais $E_{0x} = %d\text{ V/m}$ e $E_{0y} = %d\text{ V/m}$ com uma diferença de fase relativa de $\pi/2\text{ rad}$. Usando $Z_0 = 377\,\Omega$, calcule a intensidade total da onda média no tempo em $\text{W/m}^2$. Arredonde para 2 casas decimais.`, ex, ey),
			ansStr,
			fmt.Sprintf(`Componentes de polarização ortogonais não interferem na intensidade média no tempo: $I = (E_{0x}^2 + E_{0y}^2) / (2 Z_0) = (%d^2 + %d^2)/754 = %s$ $\text{W/m}^2$.`, ex, ey, ansStr),
			physicsMeta{
				unit: "W/m^2", dimension: "M T^-3",
				signConvention: "a irradiância total soma as intensidades dos modos transversais ortogonais",
				coordinates:    "base de polarização xy transversal para onda ao longo de +z",
				modelValidity:  "onda plana monocromática no vácuo",
				limitingCase:   "reduz-se à polarização circular I = E_0^2 / Z_0 quando E_0x = E_0y",
			},
			map[string]string{"Ex_Vm": strconv.Itoa(ex), "Ey_Vm": strconv.Itoa(ey)},
		)
	}
}

func genFresnelReflection(kp int) generator.Problem {
	switch kp {
	case 1:
		n2100 := randRange(100, 150)      // 1.00 to 1.50
		n1100 := randRange(n2100+20, 260) // strictly denser n1 > n2
		n1 := float64(n1100) / 100.0
		n2 := float64(n2100) / 100.0
		thC := math.Asin(n2/n1) * 180.0 / math.Pi
		ansStr := fmt2(thC)
		return makeProblem("wave_fresnel_critical", kp,
			fmt.Sprintf(`A luz viaja dentro de um núcleo óptico de índice de refração $n_1 = %s$ em direção a uma fronteira suave com revestimento de índice de refração $n_2 = %s$. Calcule o ângulo crítico $\theta_c$ para reflexão interna total em graus. Arredonde para 2 casas decimais.`, fmt2(n1), fmt2(n2)),
			ansStr,
			fmt.Sprintf(`Fazendo $\theta_t = 90^\circ$ na lei de Snell, obtém-se $\sin\theta_c = n_2 / n_1 = %s / %s$, logo $\theta_c = \arcsin(%s) = %s$ graus.`, fmt2(n2), fmt2(n1), fmt2(n2/n1), ansStr),
			physicsMeta{
				unit: "deg", dimension: "1",
				signConvention: "ângulo crítico medido a partir da normal à interface em (0, 90) graus",
				coordinates:    "plano de incidência normal à interface dielétrica",
				modelValidity:  "dielétricos sem perdas com n_1 > n_2",
				limitingCase:   "theta_c -> 90 graus quando n_2 -> n_1; a reflexão total interna não ocorre se n_1 <= n_2",
			},
			map[string]string{"n1": fmt2(n1), "n2": fmt2(n2)},
		)
	case 2:
		n1100 := randRange(100, 160)
		n2100 := randRange(n1100+15, 280)
		n1 := float64(n1100) / 100.0
		n2 := float64(n2100) / 100.0
		rPow := math.Pow((n1-n2)/(n1+n2), 2) * 100.0 // percentage reflectance
		ansStr := fmt2(rPow)
		return makeProblem("wave_fresnel_normal_r", kp,
			fmt.Sprintf(`Um feixe de luz incide sobre uma fronteira plana e lisa do meio 1 ($n_1 = %s$) para o meio 2 ($n_2 = %s$) em incidência normal (ambos os meios não magnéticos). Calcule a refletância de potência em incidência normal $R$ expressa como porcentagem (0 a 100). Arredonde para 2 casas decimais.`, fmt2(n1), fmt2(n2)),
			ansStr,
			fmt.Sprintf(`A refletância de Fresnel em incidência normal é $R = ((n_1 - n_2)/(n_1 + n_2))^2 = ((%s - %s)/(%s + %s))^2 = %s$ por cento.`, fmt2(n1), fmt2(n2), fmt2(n1), fmt2(n2), ansStr),
			physicsMeta{
				unit: "%", dimension: "1",
				signConvention: "fração de refletância de potência em [0, 100] por cento",
				coordinates:    "incidência normal (theta_i = 0) em fronteira dielétrica plana",
				modelValidity:  "dielétricos lineares não magnéticos sem perdas (R + T = 1)",
				limitingCase:   "R = 0 quando n_1 = n_2; R -> 100% quando n_2/n_1 -> infinito",
			},
			map[string]string{"n1": fmt2(n1), "n2": fmt2(n2)},
		)
	default:
		n1100 := randRange(100, 165)
		n2100 := randRange(120, 275)
		if n2100 == n1100 {
			n2100 += 18
		}
		n1 := float64(n1100) / 100.0
		n2 := float64(n2100) / 100.0
		thB := math.Atan(n2/n1) * 180.0 / math.Pi
		ansStr := fmt2(thB)
		return makeProblem("wave_fresnel_brewster", kp,
			fmt.Sprintf(`Uma onda eletromagnética $p$-polarizada se propaga do meio 1 ($n_1 = %s$) em direção a uma interface plana com o meio 2 ($n_2 = %s$), ambos não magnéticos. Calcule o ângulo polarizante de Brewster $\theta_B$ no qual a potência refletida se anula, em graus. Arredonde para 2 casas decimais.`, fmt2(n1), fmt2(n2)),
			ansStr,
			fmt.Sprintf(`A condição de Brewster $\tan\theta_B = n_2 / n_1 = %s / %s$ fornece $\theta_B = \arctan(%s) = %s$ graus.`, fmt2(n2), fmt2(n1), fmt2(n2/n1), ansStr),
			physicsMeta{
				unit: "deg", dimension: "1",
				signConvention: "ângulo polarizante medido a partir da normal à interface",
				coordinates:    "plano de incidência para onda p-polarizada",
				modelValidity:  "dielétricos sem perdas não magnéticos (mu_r1 = mu_r2 = 1)",
				limitingCase:   "theta_B = 45 graus quando n_2 -> n_1; theta_B + theta_t = 90 graus",
			},
			map[string]string{"n1": fmt2(n1), "n2": fmt2(n2)},
		)
	}
}

func genConductorsSkin(kp int) generator.Problem {
	switch kp {
	case 1:
		fKhz := randRange(2, 250)
		sigMs := randRange(4, 65) // MS/m = 1e6 S/m
		deltaMm := (1.0 / math.Sqrt(math.Pi*(float64(fKhz)*1e3)*constMu0*(float64(sigMs)*1e6))) * 1000.0
		ansStr := fmt2(deltaMm)
		return makeProblem("wave_skin_depth", kp,
			fmt.Sprintf(`Um condutor metálico não magnético ($\mu_r = 1$) de condutividade $\sigma = %d\text{ MS/m}$ transporta uma onda eletromagnética senoidal na frequência de %d kHz. Usando $\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$, calcule a profundidade pelicular de bom condutor $\delta$ em milímetros (mm). Arredonde para 2 casas decimais.`, sigMs, fKhz),
			ansStr,
			fmt.Sprintf(`A profundidade pelicular de bom condutor é $\delta = 1/\sqrt{\pi f \mu_0 \sigma} = 1/\sqrt{\pi(%d \times 10^3)(4\pi \times 10^{-7})(%d \times 10^6)} = %s$ mm.`, fKhz, sigMs, ansStr),
			physicsMeta{
				unit: "mm", dimension: "L",
				signConvention: "profundidade de penetração positiva de 1/e do campo",
				coordinates:    "profundidade z normal à superfície condutora plana",
				modelValidity:  "limite de bom condutor sigma >> omega epsilon",
				limitingCase:   "delta -> 0 quando f -> infinito ou sigma -> infinito (condutor perfeito)",
			},
			map[string]string{"sigma_MSm": strconv.Itoa(sigMs), "f_kHz": strconv.Itoa(fKhz)},
		)
	case 2:
		delta10 := randRange(10, 85) // 1.0 to 8.5 mm
		delta := float64(delta10) / 10.0
		z10 := randRange(5, 120) // 0.5 to 12.0 mm
		zMm := float64(z10) / 10.0
		// Intensity percentage surviving = 100 * exp(-2 z / delta)
		pct := 100.0 * math.Exp(-2.0*zMm/delta)
		ansStr := fmt2(pct)
		return makeProblem("wave_skin_atten", kp,
			fmt.Sprintf(`Uma onda eletromagnética entra em uma blindagem metálica plana cuja profundidade pelicular na frequência de operação é $\delta = %s\text{ mm}$. Calcule a porcentagem (0 a 100) da intensidade da onda incidente que sobrevive na profundidade $z = %s\text{ mm}$. Arredonde para 2 casas decimais.`, fmt1(delta), fmt1(zMm)),
			ansStr,
			fmt.Sprintf(`Como a intensidade escala com $E^2$, $I(z)/I_0 = e^{-2z/\delta} = e^{-2(%s)/(%s)}$, resultando em %s por cento sobrevivente.`, fmt1(zMm), fmt1(delta), ansStr),
			physicsMeta{
				unit: "%", dimension: "1",
				signConvention: "fração de intensidade atenuada em (0, 100] por cento",
				coordinates:    "profundidade de penetração z >= 0 dentro do condutor plano",
				modelValidity:  "atenuação exponencial dentro de bom condutor espesso",
				limitingCase:   "100% em z = 0; 13,53% em z = delta",
			},
			map[string]string{"delta_mm": fmt1(delta), "z_mm": fmt1(zMm)},
		)
	default:
		fKhz := randRange(5, 250)
		delta10 := randRange(10, 120) // 1.0 to 12.0 mm
		delta := float64(delta10) / 10.0
		// v_p = omega * delta = 2 * pi * (fKhz*1e3) * (delta*1e-3) = 2 * pi * fKhz * delta m/s
		vp := 2.0 * math.Pi * float64(fKhz) * delta
		ansStr := fmt2(vp)
		return makeProblem("wave_skin_vp", kp,
			fmt.Sprintf(`Dentro de um bom condutor na frequência de %d kHz, a profundidade pelicular é $\delta = %s\text{ mm}$. Usando a relação de bom condutor $v_p = \omega\delta$, calcule a velocidade de fase da onda dentro do condutor em m/s. Arredonde para 2 casas decimais.`, fKhz, fmt1(delta)),
			ansStr,
			fmt.Sprintf(`Com $\omega = 2\pi f = 2\pi(%d \times 10^3)$ rad/s e $\delta = %s \times 10^{-3}$ m, a velocidade de fase é $v_p = \omega\delta = %s$ m/s.`, fKhz, fmt1(delta), ansStr),
			physicsMeta{
				unit: "m/s", dimension: "L T^-1",
				signConvention: "velocidade de fase positiva para o interior do condutor",
				coordinates:    "eixo de propagação normal dentro do bom condutor",
				modelValidity:  "limite de bom condutor Re(k) = Im(k) = 1/delta",
				limitingCase:   "v_p << c dentro de metais; v_p -> 0 quando sigma -> infinito",
			},
			map[string]string{"f_kHz": strconv.Itoa(fKhz), "delta_mm": fmt1(delta)},
		)
	}
}

func genWaveguides(kp int) generator.Problem {
	switch kp {
	case 1:
		aMm10 := randRange(100, 850) // 10.0 to 85.0 mm (751 choices)
		aMm := float64(aMm10) / 10.0
		n100 := randRange(100, 220) // dielectric fill n = 1.00 to 2.20
		nIdx := float64(n100) / 100.0
		// f_10 in GHz = (c / (2 * n * a)) / 1e9 = 3e8 / (2 * nIdx * aMm * 1e-3) / 1e9 = 150 / (nIdx * aMm)
		f10Ghz := 150.0 / (nIdx * aMm)
		ansStr := fmt2(f10Ghz)
		return makeProblem("wave_wg_te10", kp,
			fmt.Sprintf(`Um guia de onda metálico retangular de largura interna maior $a = %s\text{ mm}$ é preenchido com um dielétrico sem perdas de índice de refração $n = %s$. Usando $c = 3 \times 10^8\text{ m/s}$, calcule a frequência de corte dominante $\text{TE}_{10}$ $f_{10}$ em gigahertz (GHz). Arredonde para 2 casas decimais.`, fmt1(aMm), fmt2(nIdx)),
			ansStr,
			fmt.Sprintf(`Para o modo dominante $\text{TE}_{10}$, $f_{10} = c / (2 n a) = (3 \times 10^8) / (2(%s)(%s \times 10^{-3})) = %s$ GHz.`, fmt2(nIdx), fmt1(aMm), ansStr),
			physicsMeta{
				unit: "GHz", dimension: "T^-1",
				signConvention: "frequência de corte de propagação mais baixa positiva",
				coordinates:    "seção transversal retangular do guia de onda a x b (a > b)",
				modelValidity:  "paredes condutoras ideais preenchidas com dielétrico linear sem perdas",
				limitingCase:   "ondas abaixo de f_10 decaem evanescentemente; reduz-se a c/(2a) no vácuo",
			},
			map[string]string{"a_mm": fmt1(aMm), "n": fmt2(nIdx)},
		)
	case 2:
		aMm := randRange(20, 75)
		bMm := randRange(10, aMm-4)
		mMode := randRange(1, 3)
		nMode := randRange(1, 3)
		// air-filled f_mn in GHz = (c/2) * sqrt((m/a)^2 + (n/b)^2) / 1e9 = 150 * sqrt((m/aMm)^2 + (n/bMm)^2)
		fMn := 150.0 * math.Hypot(float64(mMode)/float64(aMm), float64(nMode)/float64(bMm))
		ansStr := fmt2(fMn)
		return makeProblem("wave_wg_temn", kp,
			fmt.Sprintf(`Um guia de onda retangular preenchido com ar tem largura interna $a = %d\text{ mm}$ e altura $b = %d\text{ mm}$. Usando $c = 3 \times 10^8\text{ m/s}$, calcule a frequência de corte do modo $\text{TE}_{%d%d}$ em gigahertz (GHz). Arredonde para 2 casas decimais.`, aMm, bMm, mMode, nMode),
			ansStr,
			fmt.Sprintf(`Aplicando $f_{mn} = \frac{c}{2}\sqrt{(m/a)^2 + (n/b)^2}$ com $m = %d$, $n = %d$, $a = %d$ mm e $b = %d$ mm, obtém-se $f_{%d%d} = %s$ GHz.`, mMode, nMode, aMm, bMm, mMode, nMode, ansStr),
			physicsMeta{
				unit: "GHz", dimension: "T^-1",
				signConvention: "frequência de corte modal positiva",
				coordinates:    "seção transversal retangular 0 <= x <= a, 0 <= y <= b",
				modelValidity:  "guia de onda retangular condutor ideal preenchido com ar",
				limitingCase:   "reduz-se a c/(2a) quando m = 1 e n = 0",
			},
			map[string]string{"a_mm": strconv.Itoa(aMm), "b_mm": strconv.Itoa(bMm), "m": strconv.Itoa(mMode), "n": strconv.Itoa(nMode)},
		)
	default:
		fc10 := randRange(25, 95) // 2.5 to 9.5 GHz
		fc := float64(fc10) / 10.0
		f10 := randRange(fc10+12, fc10+150) // strictly above cutoff
		freq := float64(f10) / 10.0
		// group velocity v_g in 10^8 m/s = 3.0 * sqrt(1 - (fc/f)^2)
		vg8 := 3.0 * math.Sqrt(1.0-(fc/freq)*(fc/freq))
		ansStr := fmt2(vg8)
		return makeProblem("wave_wg_vg", kp,
			fmt.Sprintf(`Um sinal de micro-ondas na frequência %s GHz propaga-se em um modo de guia de onda retangular preenchido com vácuo cuja frequência de corte é $f_c = %s\text{ GHz}$. Usando $c = 3 \times 10^8\text{ m/s}$, calcule sua velocidade de grupo $v_g$ em unidades de $10^8\text{ m/s}$. Arredonde para 2 casas decimais.`, fmt1(freq), fmt1(fc)),
			ansStr,
			fmt.Sprintf(`A dispersão no guia de onda dá $v_g = c\sqrt{1 - (f_c/f)^2} = 3\sqrt{1 - (%s/%s)^2} = %s \times 10^8$ m/s.`, fmt1(fc), fmt1(freq), ansStr),
			physicsMeta{
				unit: "10^8 m/s", dimension: "L T^-1",
				signConvention: "velocidade de propagação de energia subluminal positiva ao longo do eixo do guia de onda",
				coordinates:    "coordenada de propagação axial z",
				modelValidity:  "modo propagante f > f_c em guia de onda de vácuo sem perdas",
				limitingCase:   "v_g -> 0 quando f -> f_c+; v_g -> c quando f >> f_c",
			},
			map[string]string{"f_GHz": fmt1(freq), "fc_GHz": fmt1(fc)},
		)
	}
}

func genResonantCavities(kp int) generator.Problem {
	switch kp {
	case 1:
		aMm := randRange(25, 85)
		bMm := randRange(20, 75)
		dMm := randRange(20, 75)
		// TE_101 or TM_111: pick p=1, m=1, n=1 (always valid for both TE and TM!)
		f111 := 150.0 * math.Sqrt(1.0/float64(aMm*aMm)+1.0/float64(bMm*bMm)+1.0/float64(dMm*dMm))
		ansStr := fmt2(f111)
		return makeProblem("wave_cav_f111", kp,
			fmt.Sprintf(`Uma cavidade ressonante retangular condutora evacuada tem dimensões internas $a = %d\text{ mm}$, $b = %d\text{ mm}$ e $d = %d\text{ mm}$. Usando $c = 3 \times 10^8\text{ m/s}$, calcule a frequência de ressonância $f_{111}$ do modo $(1, 1, 1)$ em gigahertz (GHz). Arredonde para 2 casas decimais.`, aMm, bMm, dMm),
			ansStr,
			fmt.Sprintf(`Aplicando $f_{mnp} = \frac{c}{2}\sqrt{(m/a)^2 + (n/b)^2 + (p/d)^2}$ para $(1, 1, 1)$, obtém-se $f_{111} = %s$ GHz.`, ansStr),
			physicsMeta{
				unit: "GHz", dimension: "T^-1",
				signConvention: "frequência de ressonância de onda estacionária discreta positiva",
				coordinates:    "caixa retangular 3D 0 <= x <= a, 0 <= y <= b, 0 <= z <= d",
				modelValidity:  "paredes condutoras ideais envolvendo vácuo",
				limitingCase:   "reduz-se a cavidade cúbica f_111 = sqrt(3) c / (2a) quando a = b = d",
			},
			map[string]string{"a_mm": strconv.Itoa(aMm), "b_mm": strconv.Itoa(bMm), "d_mm": strconv.Itoa(dMm)},
		)
	case 2:
		fGhz10 := randRange(20, 120) // 2.0 to 12.0 GHz
		fGhz := float64(fGhz10) / 10.0
		uMj10 := randRange(10, 95) // 1.0 to 9.5 mJ
		uMj := float64(uMj10) / 10.0
		qFac := randRange(1000, 9500)
		// P_loss in kW = (2*pi * fGhz*1e9 * uMj*1e-3 / qFac) / 1e3 = 2*pi * fGhz * uMj * 1e3 / qFac
		pKw := 2.0 * math.Pi * fGhz * uMj * 1e3 / float64(qFac)
		ansStr := fmt2(pKw)
		return makeProblem("wave_cav_ploss", kp,
			fmt.Sprintf(`Uma cavidade ressonante de micro-ondas opera em $f_0 = %s\text{ GHz}$ com fator de qualidade $Q = %d$ enquanto armazena energia eletromagnética $U = %s\text{ mJ}$. Calcule a dissipação média de potência nas paredes $P_{\text{loss}}$ em quilowatts (kW). Arredonde para 2 casas decimais.`, fmt1(fGhz), qFac, fmt1(uMj)),
			ansStr,
			fmt.Sprintf(`De $Q = \omega_0 U / P_{\text{loss}}$ com $\omega_0 = 2\pi f_0$, resolvendo $P_{\text{loss}} = 2\pi f_0 U / Q$, obtém-se %s kW.`, ansStr),
			physicsMeta{
				unit: "kW", dimension: "M L^2 T^-3",
				signConvention: "perda de potência ôhmica média positiva nas paredes",
				coordinates:    "modo ressonante único da cavidade na frequência f_0",
				modelValidity:  "cavidade ressonante de alto Q (Q >> 1)",
				limitingCase:   "P_loss -> 0 quando Q -> infinito (paredes ideais sem perdas)",
			},
			map[string]string{"f0_GHz": fmt1(fGhz), "Q": strconv.Itoa(qFac), "U_mJ": fmt1(uMj)},
		)
	default:
		fMhz := randRange(400, 9500)
		qFac := randRange(500, 9500)
		// FWHM bandwidth in kHz = (fMhz * 1e6 / qFac) / 1e3 = 1000 * fMhz / qFac
		dfKhz := 1000.0 * float64(fMhz) / float64(qFac)
		ansStr := fmt2(dfKhz)
		return makeProblem("wave_cav_bandwidth", kp,
			fmt.Sprintf(`Uma cavidade ressonante sintonizada em $f_0 = %d\text{ MHz}$ tem fator de qualidade $Q = %d$. Calcule sua largura de banda de ressonância a meia potência (FWHM) $\Delta f$ em quilohertz (kHz). Arredonde para 2 casas decimais.`, fMhz, qFac),
			ansStr,
			fmt.Sprintf(`Para uma ressonância de alto $Q$, $\Delta f = f_0 / Q = (%d \times 10^3\text{ kHz}) / %d = %s$ kHz.`, fMhz, qFac, ansStr),
			physicsMeta{
				unit: "kHz", dimension: "T^-1",
				signConvention: "largura espectral FWHM positiva",
				coordinates:    "pico de ressonância lorentziano no domínio da frequência",
				modelValidity:  "aproximação de cavidade de alto Q, Q >> 1",
				limitingCase:   "a largura de banda tende a zero quando Q -> infinito",
			},
			map[string]string{"f0_MHz": strconv.Itoa(fMhz), "Q": strconv.Itoa(qFac)},
		)
	}
}

func genRetardedPotentials(kp int) generator.Problem {
	switch kp {
	case 1:
		tNs := randRange(500, 4500)
		rM := randRange(15, 140)
		// delay in ns = (rM / 3e8) * 1e9 = rM * 10 / 3
		trNs := float64(tNs) - float64(rM)*10.0/3.0
		ansStr := fmt2(trNs)
		return makeProblem("wave_ret_time", kp,
			fmt.Sprintf(`Um observador localizado a %d m de uma fonte eletromagnética localizada registra uma medição de campo no tempo de laboratório $t = %d\text{ ns}$. Usando $c = 3 \times 10^8\text{ m/s}$, calcule o tempo retardado $t_r$ na fonte em nanossegundos (ns). Arredonde para 2 casas decimais.`, rM, tNs),
			ansStr,
			fmt.Sprintf(`O atraso causal de propagação da luz é $r/c = %d / (3 \times 10^8) = %s$ ns, então $t_r = t - r/c = %d - %s = %s$ ns.`, rM, fmt2(float64(rM)*10.0/3.0), tNs, fmt2(float64(rM)*10.0/3.0), ansStr),
			physicsMeta{
				unit: "ns", dimension: "T",
				signConvention: "o tempo retardado t_r = t - R/c precede estritamente o tempo de observação t",
				coordinates:    "separação euclidiana R entre fonte e observador no vácuo",
				modelValidity:  "propagação causal no cone de luz no calibre de Lorenz",
				limitingCase:   "t_r -> t quando R -> 0 (limite estático instantâneo)",
			},
			map[string]string{"r_m": strconv.Itoa(rM), "t_ns": strconv.Itoa(tNs)},
		)
	case 2:
		// Compact source Q(t) = qRate * t (in nC, with t in ns -> qRate in nC/ns = A) for t >= 0
		// At observation time t_ns and distance r_m, t_r = t_ns - r_m * 10/3 > 0, Q(t_r) = qRate * t_r (nC), V = 9e9 * (Q_nC * 1e-9) / r_m = 9 * Q_nC / r_m
		rM := randRange(12, 90)
		delayNs := int(math.Ceil(float64(rM) * 10.0 / 3.0))
		tNs := randRange(delayNs+15, delayNs+250)
		qRate := randRange(2, 25) // nC per ns
		trNs := float64(tNs) - float64(rM)*10.0/3.0
		vVolt := 9.0 * float64(qRate) * trNs / float64(rM)
		ansStr := fmt2(vVolt)
		return makeProblem("wave_ret_scalar_v", kp,
			fmt.Sprintf(`Uma fonte compacta na origem aumenta linearmente sua carga líquida como $Q(t) = %d t\text{ nC}$ para $t \ge 0$ (com $t$ em nanossegundos). Usando $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$ e $c = 3 \times 10^8\text{ m/s}$, calcule o potencial escalar retardado $V(r, t)$ a uma distância $r = %d\text{ m}$ e tempo $t = %d\text{ ns}$ em volts. Arredonde para 2 casas decimais.`, qRate, rM, tNs),
			ansStr,
			fmt.Sprintf(`O tempo retardado é $t_r = %d - %d/(0.3) = %s$ ns, resultando em $Q(t_r) = %s$ nC e $V = k_e Q(t_r)/r = %s$ V.`, tNs, rM, fmt2(trNs), fmt2(float64(qRate)*trNs), ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "potencial escalar retardado positivo de uma carga fonte positiva",
				coordinates:    "distância radial r de uma fonte compacta na origem",
				modelValidity:  "potencial escalar retardado no calibre de Lorenz para fonte compacta r >> d",
				limitingCase:   "V = 0 para todo t <= r/c antes de a informação causal chegar",
			},
			map[string]string{"qRate_nCns": strconv.Itoa(qRate), "r_m": strconv.Itoa(rM), "t_ns": strconv.Itoa(tNs)},
		)
	default:
		freqMhz := randRange(15, 450)
		rM := randRange(10, 150)
		// delay phase delta_phi = 2 * pi * f * r / c = 2*pi * (freqMhz*1e6) * rM / 3e8 = 2*pi * freqMhz * rM / 300
		dPhi := 2.0 * math.Pi * float64(freqMhz*rM) / 300.0
		ansStr := fmt2(dPhi)
		return makeProblem("wave_ret_phase", kp,
			fmt.Sprintf(`Uma fonte de corrente harmônica oscila na frequência de %d MHz no vácuo. Usando $c = 3 \times 10^8\text{ m/s}$, calcule o atraso de fase causal de propagação $\Delta\phi = \omega r / c$ sofrido pelo potencial vetorial retardado a uma distância $r = %d\text{ m}$ em radianos. Arredonde para 2 casas decimais.`, freqMhz, rM),
			ansStr,
			fmt.Sprintf(`Com $\omega = 2\pi(%d \times 10^6)$ rad/s, o atraso de fase de retardo é $\Delta\phi = \omega r / c = 2\pi(%d)(%d)/300 = %s$ rad.`, freqMhz, freqMhz, rM, ansStr),
			physicsMeta{
				unit: "rad", dimension: "1",
				signConvention: "atraso de fase positivo kr = omega r / c",
				coordinates:    "separação radial r no vácuo",
				modelValidity:  "fonte localizada harmônica no calibre de Lorenz",
				limitingCase:   "Delta phi << 1 define o regime quase-estático de campo próximo r << lambda",
			},
			map[string]string{"f_MHz": strconv.Itoa(freqMhz), "r_m": strconv.Itoa(rM)},
		)
	}
}

func genDipoleRadiation(kp int) generator.Problem {
	switch kp {
	case 1:
		// Oscillating dipole power scaling & exact formula: <P> = mu0 * p0^2 * omega^4 / (12 pi c)
		// Take p0 in nC*m (10..150), omega in 10^9 rad/s (1.0..9.0 -> w10 = 10..90)
		// <P> in mW = (4*pi*1e-7) * (p0*1e-9)^2 * (w*1e9)^4 / (12*pi*3e8) * 1e3 = (1e-7 * p0^2 * w^4 * 1e18 / 9e8) * 1e3 = p0^2 * w^4 * 1e5 / 9? Wait!
		// Let's compute carefully: 4*pi*1e-7 / (12*pi*3e8) = 1e-7 / (9e8) = (1/9)*1e-15.
		// p0^2 = p0_nCm^2 * 1e-18. w^4 = w_G^4 * 1e36.
		// Product = (1/9) * 1e-15 * 1e-18 * 1e36 * p0_nCm^2 * w_G^4 = (1/9) * 1e3 * p0_nCm^2 * w_G^4 W! That's kW if p0~10, w~1.
		// Let's use p0 in pC*m (10..180 -> 1e-12 C*m) and omega in 10^9 rad/s (1.0..8.0):
		// p0^2 * 1e-24 * w^4 * 1e36 * (1/9)*1e-15 = (1/9) * 1e-3 * p0^2 * w^4 W = (1/9) * p0^2 * w^4 mW!
		// Check: p0 = 30 pC*m, w = 2e9 rad/s -> (1/9)*900*16 = 1600 mW = 1.6 W! Super realistic and clean!
		pPcm := randRange(10, 140)
		w10 := randRange(10, 65) // 1.0 to 6.5 x 10^9 rad/s
		wG := float64(w10) / 10.0
		pMw := (constMu0 * math.Pow(float64(pPcm)*1e-12, 2) * math.Pow(wG*1e9, 4) / (12.0 * math.Pi * constC)) * 1e3
		ansStr := fmt2(pMw)
		return makeProblem("wave_dip_power", kp,
			fmt.Sprintf(`Um dipolo elétrico oscilante no vácuo tem amplitude do momento de dipolo $p_0 = %d\text{ pC}\cdot\text{m}$ e frequência angular $\omega = %s \times 10^9\text{ rad/s}$. Usando $\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$ e $c = 3 \times 10^8\text{ m/s}$, calcule sua potência radiada média no tempo $\langle P \rangle$ em miliwatts (mW). Arredonde para 2 casas decimais.`, pPcm, fmt1(wG)),
			ansStr,
			fmt.Sprintf(`A potência de radiação do dipolo é $\langle P \rangle = \mu_0 p_0^2 \omega^4 / (12\pi c) = %s$ mW.`, ansStr),
			physicsMeta{
				unit: "mW", dimension: "M L^2 T^-3",
				signConvention: "potência total média no tempo positiva radiada através de uma esfera distante",
				coordinates:    "zona de radiação distante integrada sobre todos os ângulos sólidos",
				modelValidity:  "dipolo elétrico oscilante ideal d << lambda no vácuo",
				limitingCase:   "escala como omega^4 (lei de espalhamento de Rayleigh); anula-se no limite estático omega -> 0",
			},
			map[string]string{"p0_pCm": strconv.Itoa(pPcm), "omega_1e9": fmt1(wG)},
		)
	case 2:
		// Short Hertzian dipole radiation resistance R_rad = 80 * pi^2 * (d/lambda)^2 and power = 0.5 * I0^2 * R_rad
		// d in cm (5..45), lambda in m (2.0..12.0 -> lam10 = 20..120), I0 in A (1.0..10.0 -> i10 = 10..100)
		dCm := randRange(5, 45)
		lam10 := randRange(25, 120) // 2.5 to 12.0 m so d << lambda
		lam := float64(lam10) / 10.0
		i10 := randRange(10, 95)
		i0 := float64(i10) / 10.0
		ratio := (float64(dCm) * 1e-2) / lam
		rRad := 80.0 * math.Pi * math.Pi * ratio * ratio
		pAvg := 0.5 * i0 * i0 * rRad
		ansStr := fmt2(pAvg)
		return makeProblem("wave_dip_antenna", kp,
			fmt.Sprintf(`Uma antena dipolo hertziano curta de comprimento %d cm transporta corrente de pico uniforme $I_0 = %s\text{ A}$ no comprimento de onda $\lambda = %s\text{ m}$. Usando $R_{\text{rad}} = 80\pi^2(d/\lambda)^2\,\Omega$, calcule sua potência radiada média no tempo em watts. Arredonde para 2 casas decimais.`, dCm, fmt1(i0), fmt1(lam)),
			ansStr,
			fmt.Sprintf(`Com $d/\lambda = %s$, a resistência de radiação é $R_{\text{rad}} = 80\pi^2(d/\lambda)^2 = %s$ $\Omega$, então $\langle P \rangle = \frac{1}{2} I_0^2 R_{\text{rad}} = %s$ W.`, fmt2(ratio), fmt2(rRad), ansStr),
			physicsMeta{
				unit: "W", dimension: "M L^2 T^-3",
				signConvention: "potência média radiada positiva",
				coordinates:    "antena dipolo curta alimentada no centro de comprimento d << lambda",
				modelValidity:  "aproximação de dipolo hertziano de corrente uniforme d << lambda",
				limitingCase:   "R_rad -> 0 quadraticamente quando d/lambda -> 0",
			},
			map[string]string{"d_cm": strconv.Itoa(dCm), "I0_A": fmt1(i0), "lambda_m": fmt1(lam)},
		)
	default:
		// Larmor power: P = mu0 * q^2 * a^2 / (6 pi c) = (2/9)*1e-15 * q^2 * a^2 W
		// Use q in nC (2..45) and a in 10^15 m/s^2 (2..35):
		// P in mW = (2/9)*1e-15 * (q^2 * 1e-18) * (a^2 * 1e30) * 1e3 = (2/9) * q^2 * a^2 mW!
		// Wait: check exponents: 1e-15 * 1e-18 * 1e30 = 1e-3 W = 1 mW! Exact!
		qNc := randRange(2, 40)
		a15 := randRange(2, 35)
		pMw := (constMu0 * math.Pow(float64(qNc)*1e-9, 2) * math.Pow(float64(a15)*1e15, 2) / (6.0 * math.Pi * constC)) * 1e3
		ansStr := fmt2(pMw)
		return makeProblem("wave_dip_larmor", kp,
			fmt.Sprintf(`Uma partícula carregada não relativística com $q = %d\text{ nC}$ sofre aceleração instantânea $a = %d \times 10^{15}\text{ m/s}^2$ no vácuo. Usando $\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$ e $c = 3 \times 10^8\text{ m/s}$, calcule a potência radiada instantânea de Larmor em miliwatts (mW). Arredonde para 2 casas decimais.`, qNc, a15),
			ansStr,
			fmt.Sprintf(`A fórmula de Larmor dá $P = \mu_0 q^2 a^2 / (6\pi c) = %s$ mW.`, ansStr),
			physicsMeta{
				unit: "mW", dimension: "M L^2 T^-3",
				signConvention: "potência total instantânea radiada positiva",
				coordinates:    "carga pontual acelerada não relativística no vácuo",
				modelValidity:  "limite de Larmor não relativístico v << c",
				limitingCase:   "P = 0 para velocidade uniforme (a = 0); velocidades relativísticas exigem correção de Lienard",
			},
			map[string]string{"q_nC": strconv.Itoa(qNc), "a_1e15": strconv.Itoa(a15)},
		)
	}
}

func genFieldTensor(kp int) generator.Problem {
	switch kp {
	case 1:
		vKv := randRange(15, 240)
		dMm := randRange(2, 45)
		ey := (float64(vKv) * 1e3) / (float64(dMm) * 1e-3)
		f02MtVal := (ey / constC) * 1e3
		ansStr := fmt2(f02MtVal)
		return makeProblem("wave_tensor_f02", kp,
			fmt.Sprintf(`Uma separação de placas paralelas de largura %d mm mantida a %d kV estabelece um campo elétrico uniforme ao longo de $+\hat{\mathbf{y}}$ no vácuo. Usando a assinatura métrica $(-, +, +, +)$ com $F^{02} = E_y / c$ e $c = 3 \times 10^8\text{ m/s}$, calcule a componente do tensor de Faraday $F^{02}$ em militeslas (mT). Arredonde para 2 casas decimais.`, dMm, vKv),
			ansStr,
			fmt.Sprintf(`O campo elétrico é $E_y = V/d = (%d \times 10^3)/(%d \times 10^{-3})$ V/m, então $F^{02} = E_y / c = %s$ mT.`, vKv, dMm, ansStr),
			physicsMeta{
				unit: "mT", dimension: "M T^-2 I^-1",
				signConvention: "a assinatura (-,+,+,+) dá F^{0i} = +E_i / c e F^{mu nu} = -F^{nu mu}",
				coordinates:    "espaço-tempo de Minkowski (ct, x, y, z)",
				modelValidity:  "tensor de Faraday relativístico especial no espaço-tempo plano",
				limitingCase:   "F^{02} -> 0 quando E_y -> 0; F^{20} = -F^{02}",
			},
			map[string]string{"d_mm": strconv.Itoa(dMm), "V_kV": strconv.Itoa(vKv)},
		)
	case 2:
		// Boost along +x at beta = bPct/100 (0.15 to 0.90), E_y in kV/m (10..250), B_z in mT (1..25)
		// E_y' = gamma * (E_y - v * B_z) in kV/m
		bPct := randRange(15, 90)
		beta := float64(bPct) / 100.0
		gamma := 1.0 / math.Sqrt(1.0-beta*beta)
		eyKv := randRange(20, 350)
		bzUt := randRange(100, 3500) // uT -> v * B_z in kV/m = (beta * 3e8) * (bzUt * 1e-6) / 1e3 = 0.3 * beta * bzUt
		eyPrime := gamma * (float64(eyKv) - 0.3*beta*float64(bzUt))
		ansStr := fmt2(eyPrime)
		return makeProblem("wave_tensor_boost_e", kp,
			fmt.Sprintf(`No referencial $S$, um campo uniforme tem $E_y = %d\text{ kV/m}$ e $B_z = %d\,\mu\text{T}$. O referencial inercial $S'$ se move ao longo de $+x$ com velocidade $v = %s c$ ($c = 3 \times 10^8\text{ m/s}$). Calcule a componente transformada do campo elétrico $E_y'$ no referencial $S'$ em kV/m. Arredonde para 2 casas decimais.`, eyKv, bzUt, fmt2(beta)),
			ansStr,
			fmt.Sprintf(`Com $\gamma = 1/\sqrt{1 - %s^2} = %s$ e $v B_z = %s$ kV/m, a transformação de Lorentz do campo dá $E_y' = \gamma(E_y - v B_z) = %s$ kV/m.`, fmt2(beta), fmt2(gamma), fmt2(0.3*beta*float64(bzUt)), ansStr),
			physicsMeta{
				unit: "kV/m", dimension: "M L T^-3 I^-1",
				signConvention: "o referencial S' impulsionado ao longo de +x dá E_y' = gamma(E_y - v B_z)",
				coordinates:    "impulso de Lorentz padrão ao longo do eixo +x",
				modelValidity:  "relatividade especial em referenciais inerciais (|beta| < 1)",
				limitingCase:   "reduz-se ao campo de movimento E_y - v B_z para beta << 1",
			},
			map[string]string{"Ey_kVm": strconv.Itoa(eyKv), "Bz_uT": strconv.Itoa(bzUt), "beta": fmt2(beta)},
		)
	default:
		// Combined longitudinal (unchanged) + transverse (boosted) magnitude:
		// Frame S has E_x (kV/m) and E_y (kV/m), B = 0. Boost along +x at beta: E_x' = E_x, E_y' = gamma * E_y -> |E'| = sqrt(E_x^2 + (gamma E_y)^2)
		exKv := randRange(15, 220)
		eyKv := randRange(15, 220)
		bPct := randRange(15, 88)
		beta := float64(bPct) / 100.0
		gamma := 1.0 / math.Sqrt(1.0-beta*beta)
		ePrimeMag := math.Hypot(float64(exKv), gamma*float64(eyKv))
		ansStr := fmt2(ePrimeMag)
		return makeProblem("wave_tensor_longitudinal", kp,
			fmt.Sprintf(`No referencial $S$, um campo puramente elétrico ($\mathbf{B} = \mathbf{0}$) tem componentes $E_x = %d\text{ kV/m}$ e $E_y = %d\text{ kV/m}$. O referencial $S'$ se move ao longo de $+x$ com velocidade $v = %s c$. Usando $E_x' = E_x$ e $E_y' = \gamma E_y$, calcule o módulo total do campo elétrico $|\mathbf{E}'|$ medido em $S'$ em kV/m. Arredonde para 2 casas decimais.`, exKv, eyKv, fmt2(beta)),
			ansStr,
			fmt.Sprintf(`O campo longitudinal $E_x' = %d$ kV/m é invariante enquanto o transversal $E_y' = \gamma E_y = %s$ kV/m ($\gamma = %s$). Assim, $|\mathbf{E}'| = \sqrt{(E_x')^2 + (E_y')^2} = %s$ kV/m.`, exKv, fmt2(gamma*float64(eyKv)), fmt2(gamma), ansStr),
			physicsMeta{
				unit: "kV/m", dimension: "M L T^-3 I^-1",
				signConvention: "módulo positivo com E_paralelo invariante e E_perp escalado por gamma",
				coordinates:    "impulso ao longo do eixo x a partir do referencial de repouso puramente elétrico",
				modelValidity:  "impulso de Lorentz relativístico especial com B = 0 no referencial S",
				limitingCase:   "|E'| -> |E| quando beta -> 0; a componente longitudinal nunca adquire gamma",
			},
			map[string]string{"Ex_kVm": strconv.Itoa(exKv), "Ey_kVm": strconv.Itoa(eyKv), "beta": fmt2(beta)},
		)
	}
}

func genCovariantMaxwell(kp int) generator.Problem {
	switch kp {
	case 1:
		// First Lorentz invariant B^2 - E^2/c^2 in T^2 (or mT^2):
		// Give E in MV/m (30..900 -> E/c in T = E_MV / 300 -> in mT = E_MV * 10 / 3) and B in T (0.5..9.5 -> b10 = 5..95)
		eMvm := randRange(30, 900)
		b10 := randRange(5, 95)
		bT := float64(b10) / 10.0
		ecT := float64(eMvm) * 1e6 / constC
		inv1 := bT*bT - ecT*ecT
		ansStr := fmt2(inv1)
		return makeProblem("wave_cov_inv1", kp,
			fmt.Sprintf(`Em um referencial inercial, campos uniformes têm módulos $E = %d\text{ MV/m}$ e $B = %s\text{ T}$. Usando $c = 3 \times 10^8\text{ m/s}$, calcule o primeiro invariante de Lorentz dos campos $B^2 - E^2 / c^2$ em $\text{T}^2$. Arredonde para 2 casas decimais.`, eMvm, fmt1(bT)),
			ansStr,
			fmt.Sprintf(`Convertendo $E/c = (%d \times 10^6)/(3 \times 10^8) = %s$ T, obtém-se $B^2 - E^2/c^2 = (%s)^2 - (%s)^2 = %s$ $\text{T}^2$.`, eMvm, fmt2(ecT), fmt1(bT), fmt2(ecT), ansStr),
			physicsMeta{
				unit: "T^2", dimension: "M^2 T^-4 I^-2",
				signConvention: "invariante positivo indica campo dominado pelo magnético; negativo indica dominado pelo elétrico",
				coordinates:    "escalar de Lorentz (1/2) F_{mu nu} F^{mu nu}",
				modelValidity:  "invariante relativístico especial exato em todos os referenciais inerciais",
				limitingCase:   "anula-se identicamente para uma onda eletromagnética plana no vácuo (E = c B)",
			},
			map[string]string{"E_MVm": strconv.Itoa(eMvm), "B_T": fmt1(bT)},
		)
	case 2:
		// Second pseudoscalar invariant I_2 = E dot B in kV*T/m = Ex*Bx + Ey*By + Ez*Bz
		ex := randNonZero(-45, 45)
		ey := randNonZero(-45, 45)
		bx10 := randNonZero(-40, 40)
		by10 := randNonZero(-40, 40)
		bx := float64(bx10) / 10.0
		by := float64(by10) / 10.0
		inv2 := float64(ex)*bx + float64(ey)*by
		ansStr := fmt2(inv2)
		return makeProblem("wave_cov_inv2", kp,
			fmt.Sprintf(`Em um referencial inercial, os campos eletromagnéticos são $\mathbf{E} = \bigl((%d)\hat{\mathbf{x}} + (%d)\hat{\mathbf{y}}\bigr)\text{ kV/m}$ e $\mathbf{B} = \bigl((%s)\hat{\mathbf{x}} + (%s)\hat{\mathbf{y}}\bigr)\text{ T}$. Calcule o invariante pseudoscalar de Lorentz $\mathbf{E}\cdot\mathbf{B}$ em $\text{kV}\cdot\text{T/m}$. Arredonde para 2 casas decimais.`, ex, ey, fmt1(bx), fmt1(by)),
			ansStr,
			fmt.Sprintf(`Calculando o produto escalar, obtém-se $\mathbf{E}\cdot\mathbf{B} = (%d)(%s) + (%d)(%s) = %s$ $\text{kV}\cdot\text{T/m}$, idêntico em todos os referenciais impulsionados.`, ex, fmt1(bx), ey, fmt1(by), ansStr),
			physicsMeta{
				unit: "kV T/m", dimension: "M^2 L T^-5 I^-2",
				signConvention: "invariante pseudoscalar com sinal inalterado sob impulsos de Lorentz próprios",
				coordinates:    "componentes cartesianas do campo em um ponto do espaço-tempo",
				modelValidity:  "invariante pseudoscalar relativístico exato da contração com o tensor dual",
				limitingCase:   "E dot B = 0 é condição necessária para impulsionar e anular E ou B",
			},
			map[string]string{"Ex_kVm": strconv.Itoa(ex), "Ey_kVm": strconv.Itoa(ey), "Bx_T": fmt1(bx), "By_T": fmt1(by)},
		)
	default:
		// Four-current Lorentz boost of charge density: rho' = gamma * (rho - (v/c^2) J_x)
		// Take rho in uC/m^3 (-20..80), J_x in MA/m^2 (10..250 -> 1e6 A/m^2), beta = bPct/100 (0.15..0.85)
		// (v/c^2) J_x = (beta / 3e8) * (Jx * 1e6) = (beta * Jx / 300) C/m^3 = (beta * Jx / 300) * 1e6 uC/m^3 -> wait, let's use J_x in kA/m^2 (10..450)!
		// (beta / 3e8) * (Jx_kA * 1e3) * 1e6 uC/m^3 = beta * Jx_kA * 10 / 3 uC/m^3!
		// Check: beta = 0.6, Jx = 300 kA/m^2 -> 0.6 * 300 * 10 / 3 = 600 uC/m^3? No: 0.6 / 3e8 * 3e5 = 6e-4 C/m^3 = 600 uC/m^3! Exact!
		// Let's use rho in uC/m^3 (10..400), Jx in kA/m^2 (15..350), beta in 0.15..0.85.
		rhoUc := randRange(10, 400)
		jxKa := randRange(15, 350)
		bPct := randRange(15, 85)
		beta := float64(bPct) / 100.0
		gamma := 1.0 / math.Sqrt(1.0-beta*beta)
		rhoPrime := gamma * (float64(rhoUc) - (beta*float64(jxKa)*1e3/constC)*1e6)
		ansStr := fmt2(rhoPrime)
		return makeProblem("wave_cov_four_current", kp,
			fmt.Sprintf(`Um feixe estacionário no referencial $S$ carrega densidade de carga $\rho = %d\,\mu\text{C/m}^3$ e densidade de corrente $J_x = %d\text{ kA/m}^2$ ao longo de $+x$. O referencial $S'$ se move ao longo de $+x$ com velocidade $v = %s c$ ($c = 3 \times 10^8\text{ m/s}$). Calcule a densidade de carga transformada $\rho'$ medida em $S'$ em $\mu\text{C/m}^3$. Arredonde para 2 casas decimais.`, rhoUc, jxKa, fmt2(beta)),
			ansStr,
			fmt.Sprintf(`Transformando a quadricorrente $J^\mu = (c\rho, \mathbf{J})$ com $\gamma = %s$ obtém-se $\rho' = \gamma(\rho - v J_x / c^2) = %s$ $\mu\text{C/m}^3$.`, fmt2(gamma), ansStr),
			physicsMeta{
				unit: "uC/m^3", dimension: "I T L^-3",
				signConvention: "densidade de carga com sinal no referencial inercial impulsionado S'",
				coordinates:    "impulso de Lorentz ao longo do eixo +x da quadricorrente J^mu",
				modelValidity:  "transformação relativística especial exata da quadricorrente",
				limitingCase:   "fio neutro (rho = 0, J_x != 0) adquire rho' = -gamma v J_x / c^2 não nulo",
			},
			map[string]string{"rho_uCm3": strconv.Itoa(rhoUc), "Jx_kAm2": strconv.Itoa(jxKa), "beta": fmt2(beta)},
		)
	}
}
