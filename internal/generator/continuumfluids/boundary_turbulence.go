package continuumfluids

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 41. fluids.bt.buckingham_pi

func genBuckinghamKP1(cid string, kp int) generator.Problem {
	// Drag coefficient C_D = 8 F / (pi rho U^2 d^2).
	fHund := limit(100, 10000)
	rho := limit(700, 1300)
	uHund := limit(100, 2000)
	dMm := limit(5, 300)
	F := float64(fHund) / 100.0
	U := float64(uHund) / 100.0
	d := float64(dMm) / 1000.0
	cd := 8.0 * F / (math.Pi * float64(rho) * U * U * d * d)
	ans := fmt3(cd)
	q := fmt.Sprintf("Uma esfera de diâmetro %d mm sofre uma força de arrasto de %s N em um escoamento de densidade %d kg/m³ e velocidade %s m/s. Usando o coeficiente de arrasto de Buckingham-Pi $C_D = 2F/(\\rho U^2 A)$ com $A = \\pi d^2/4$, calcule $C_D$.", dMm, fmt2(F), rho, fmt2(U))
	ex := fmt.Sprintf("Substituindo a área frontal, obtém-se $C_D = 8F/(\\pi\\rho U^2 d^2) = %s$.", ans)
	return mkProblem(cid, "bt_buckingham_drag_coefficient", kp, q, ans, ex, meta("1", "dimensionless", "coeficiente de arrasto positivo", "esfera em escoamento uniforme de aproximação", "escoamento incompressível permanente com arrasto de forma e de superfície agrupados no coeficiente de arrasto", "força nula resulta em coeficiente de arrasto nulo"), map[string]string{
		"F_N":      fmt2(F),
		"rho_kgm3": strconv.Itoa(rho),
		"U_ms":     fmt2(U),
		"d_mm":     strconv.Itoa(dMm),
	})
}

func genBuckinghamKP2(cid string, kp int) generator.Problem {
	// Strouhal number St = f L / U.
	fHz := limit(1, 500)
	lMm := limit(10, 1000)
	uHund := limit(100, 3000)
	L := float64(lMm) / 1000.0
	U := float64(uHund) / 100.0
	st := float64(fHz) * L / U
	ans := fmt3(st)
	q := fmt.Sprintf("Uma esteira de vórtices desprende-se a %d Hz atrás de um corpo de comprimento característico %d mm em um escoamento de velocidade %s m/s. Calcule o número de Strouhal adimensional $St = fL/U$.", fHz, lMm, fmt2(U))
	ex := fmt.Sprintf("O número de Strouhal obtido pela análise dimensional é $St = fL/U = %s$.", ans)
	return mkProblem(cid, "bt_buckingham_strouhal", kp, q, ans, ex, meta("1", "dimensionless", "razão de frequência de desprendimento positiva", "corpo de comprimento característico L em escoamento uniforme", "desprendimento periódico de vórtices com escoamento incompressível", "f -> 0 resulta em St -> 0"), map[string]string{
		"f_Hz": strconv.Itoa(fHz),
		"L_mm": strconv.Itoa(lMm),
		"U_ms": fmt2(U),
	})
}

func genBuckinghamKP3(cid string, kp int) generator.Problem {
	// Euler number Eu = delta p / (rho U^2).
	dpKPa := limit(1, 500)
	rho := limit(700, 1300)
	uHund := limit(100, 2000)
	U := float64(uHund) / 100.0
	eu := float64(dpKPa) * 1000.0 / (float64(rho) * U * U)
	ans := fmt3(eu)
	q := fmt.Sprintf("Um escoamento de densidade %d kg/m³ e velocidade %s m/s sofre uma perda de pressão de %d kPa. Calcule o número de Euler adimensional $Eu = \\Delta p/(\\rho U^2)$.", rho, fmt2(U), dpKPa)
	ex := fmt.Sprintf("A perda de pressão escala com a pressão dinâmica $\\rho U^2$, resultando em $Eu = %s$.", ans)
	return mkProblem(cid, "bt_buckingham_euler_number", kp, q, ans, ex, meta("1", "dimensionless", "coeficiente de perda de pressão positivo", "escoamento uniforme através de um dispositivo", "escoamento incompressível com escala de pressão dinâmica", "delta p = 0 resulta em Eu = 0"), map[string]string{
		"dp_kPa":   strconv.Itoa(dpKPa),
		"rho_kgm3": strconv.Itoa(rho),
		"U_ms":     fmt2(U),
	})
}

// 42. fluids.bt.reynolds_mach_froude

func genSimilarityKP1(cid string, kp int) generator.Problem {
	// Reynolds number Re = rho U L / mu.
	rho := limit(700, 1300)
	uHund := limit(10, 3000)
	lMm := limit(1, 1000)
	muMPas := limit(1, 500)
	U := float64(uHund) / 100.0
	L := float64(lMm)
	re := float64(rho) * U * L / float64(muMPas)
	ans := fmt2(re)
	q := fmt.Sprintf("Um fluido de densidade %d kg/m³ e viscosidade %d mPa s move-se a %s m/s em torno de um corpo de comprimento %d mm. Calcule o número de Reynolds usando $Re = \\rho U L/\\mu$.", rho, muMPas, fmt2(U), lMm)
	ex := fmt.Sprintf("Com $L = %d$ mm e $\\mu = %d$ mPa s, $Re = \\rho U L/\\mu = %s$.", lMm, muMPas, ans)
	return mkProblem(cid, "bt_similarity_reynolds", kp, q, ans, ex, meta("1", "dimensionless", "número de Reynolds positivo", "comprimento do corpo L em escoamento uniforme", "escoamento incompressível com densidade e viscosidade constantes", "U -> 0 resulta em Re -> 0"), map[string]string{
		"rho_kgm3": strconv.Itoa(rho),
		"U_ms":     fmt2(U),
		"L_mm":     strconv.Itoa(lMm),
		"mu_mPas":  strconv.Itoa(muMPas),
	})
}

func genSimilarityKP2(cid string, kp int) generator.Problem {
	// Mach number M = U / sqrt(1.4 * 287 * T).
	uHund := limit(100, 20000)
	tK := limit(200, 600)
	U := float64(uHund) / 100.0
	c := math.Sqrt(1.4 * 287.0 * float64(tK))
	mach := U / c
	ans := fmt3(mach)
	q := fmt.Sprintf("Uma corrente de gás move-se a %s m/s através de ar a %d K. Usando $c = \\sqrt{\\gamma R T}$ com $\\gamma = 1.4$ e $R = 287$ J/(kg K), calcule o número de Mach.", fmt2(U), tK)
	ex := fmt.Sprintf("A velocidade do som é $c = \\sqrt{1.4 \\times 287 \\times %d} = %s$ m/s, logo $M = U/c = %s$.", tK, fmt2(c), ans)
	return mkProblem(cid, "bt_similarity_mach", kp, q, ans, ex, meta("1", "dimensionless", "número de Mach positivo", "corrente de gás ideal à temperatura T", "gás caloricamente perfeito com gama = 1.4", "T -> 0 resulta em c -> 0 e M -> infinito"), map[string]string{
		"U_ms": fmt2(U),
		"T_K":  strconv.Itoa(tK),
	})
}

func genSimilarityKP3(cid string, kp int) generator.Problem {
	// Froude number Fr = U / sqrt(g h).
	uHund := limit(100, 5000)
	hMm := limit(10, 1000)
	U := float64(uHund) / 100.0
	h := float64(hMm) / 1000.0
	fr := U / math.Sqrt(gravity*h)
	ans := fmt3(fr)
	q := fmt.Sprintf("Um escoamento em canal aberto move-se a %s m/s com profundidade %d mm. Usando $g = 9.81$ m/s², calcule o número de Froude $Fr = U/\\sqrt{gh}$.", fmt2(U), hMm)
	ex := fmt.Sprintf("A velocidade da onda de gravidade é $\\sqrt{gh} = %s$ m/s, logo $Fr = %s$.", fmt2(math.Sqrt(gravity*h)), ans)
	return mkProblem(cid, "bt_similarity_froude", kp, q, ans, ex, meta("1", "dimensionless", "número de Froude positivo", "escoamento em canal aberto com superfície livre", "ondas de gravidade em águas rasas com profundidade constante", "h -> infinito dá Fr -> 0"), map[string]string{
		"U_ms": fmt2(U),
		"h_mm": strconv.Itoa(hMm),
	})
}

// 43. fluids.bt.prandtl_boundary_layer

func genPrandtlKP1(cid string, kp int) generator.Problem {
	// Blasius scaling delta = 5 x / sqrt(Re_x).
	uHund := limit(10, 2000)
	xMm := limit(1, 500)
	nuMm2 := limit(1, 500)
	U := float64(uHund) / 100.0
	ReX := U * float64(xMm) * 1000.0 / float64(nuMm2)
	delta := 5.0 * float64(xMm) / math.Sqrt(ReX)
	ans := fmt3(delta)
	q := fmt.Sprintf("Uma camada limite cresce sobre uma placa plana em escoamento de velocidade %s m/s com viscosidade cinemática %d mm²/s. Calcule a estimativa da espessura da camada limite laminar $\\delta = 5x/\\sqrt{Re_x}$ em x = %d mm, em mm.", fmt2(U), nuMm2, xMm)
	ex := fmt.Sprintf("Aqui $Re_x = Ux/\\nu = %s$, então $\\delta = 5x/\\sqrt{Re_x} = %s$ mm.", fmt2(ReX), ans)
	return mkProblem(cid, "bt_prandtl_thickness_scaling", kp, q, ans, ex, meta("mm", "L", "espessura positiva da camada limite", "distância x ao longo da placa plana na direção do escoamento", "camada limite laminar com gradiente de pressão nulo abaixo da transição", "x -> 0 dá delta -> 0"), map[string]string{
		"U_ms":    fmt2(U),
		"x_mm":    strconv.Itoa(xMm),
		"nu_mm2s": strconv.Itoa(nuMm2),
	})
}

func genPrandtlKP2(cid string, kp int) generator.Problem {
	// Skin friction coefficient C_f = 0.664/sqrt(Re_x), ask 1000 C_f.
	uHund := limit(10, 2000)
	xMm := limit(1, 500)
	nuMm2 := limit(1, 500)
	U := float64(uHund) / 100.0
	ReX := U * float64(xMm) * 1000.0 / float64(nuMm2)
	cf1000 := 664.0 / math.Sqrt(ReX)
	ans := fmt3(cf1000)
	q := fmt.Sprintf("Escoamento laminar de velocidade %s m/s e viscosidade cinemática %d mm²/s passa por uma placa plana. Usando o resultado de atrito superficial de Blasius $C_f = 0.664/\\sqrt{Re_x}$, calcule $1000 C_f$ em x = %d mm.", fmt2(U), nuMm2, xMm)
	ex := fmt.Sprintf("O número de Reynolds local é $Re_x = %s$, dando $1000 C_f = 664/\\sqrt{Re_x} = %s$.", fmt2(ReX), ans)
	return mkProblem(cid, "bt_prandtl_skin_friction", kp, q, ans, ex, meta("1", "dimensionless", "coeficiente de atrito superficial positivo", "coordenada x ao longo da placa plana na direção do escoamento", "camada limite laminar sobre placa plana com gradiente de pressão nulo", "x -> 0 dá atrito superficial local ilimitado"), map[string]string{
		"U_ms":    fmt2(U),
		"x_mm":    strconv.Itoa(xMm),
		"nu_mm2s": strconv.Itoa(nuMm2),
	})
}

func genPrandtlKP3(cid string, kp int) generator.Problem {
	// Wall shear stress tau_w = 0.332 rho U^2 / sqrt(Re_x).
	rho := limit(700, 1300)
	uHund := limit(10, 2000)
	xMm := limit(1, 500)
	nuMm2 := limit(1, 500)
	U := float64(uHund) / 100.0
	ReX := U * float64(xMm) * 1000.0 / float64(nuMm2)
	tau := 0.332 * float64(rho) * U * U / math.Sqrt(ReX)
	ans := fmt3(tau)
	q := fmt.Sprintf("Uma camada limite sobre placa plana se desenvolve em fluido de densidade %d kg/m³, velocidade %s m/s e viscosidade cinemática %d mm²/s. Usando $\\tau_w = 0.332\\rho U^2/\\sqrt{Re_x}$, calcule a tensão de cisalhamento na parede em Pa em x = %d mm.", rho, fmt2(U), nuMm2, xMm)
	ex := fmt.Sprintf("Com $Re_x = %s$, a tensão de cisalhamento na parede é %s Pa.", fmt2(ReX), ans)
	return mkProblem(cid, "bt_prandtl_wall_shear", kp, q, ans, ex, meta("Pa", "M L^-1 T^-2", "cisalhamento positivo na parede sobre o fluido", "coordenada x ao longo da placa plana na direção do escoamento", "camada limite laminar com gradiente de pressão nulo", "x -> 0 dá cisalhamento infinito na parede no limite de similaridade"), map[string]string{
		"rho_kgm3": strconv.Itoa(rho),
		"U_ms":     fmt2(U),
		"x_mm":     strconv.Itoa(xMm),
		"nu_mm2s":  strconv.Itoa(nuMm2),
	})
}

// 44. fluids.bt.blasius_solution

func genBlasiusKP1(cid string, kp int) generator.Problem {
	// Blasius similarity variable eta = y sqrt(U/(nu x)).
	uHund := limit(10, 2000)
	yMm := limit(1, 100)
	xMm := limit(1, 500)
	nuMm2 := limit(1, 500)
	U := float64(uHund) / 100.0
	nu := float64(nuMm2) * 1e-6
	x := float64(xMm) * 1e-3
	y := float64(yMm) * 1e-3
	eta := y * math.Sqrt(U/(nu*x))
	ans := fmt3(eta)
	q := fmt.Sprintf("Uma camada limite laminar tem velocidade de corrente livre %s m/s e viscosidade cinemática %d mm²/s. Calcule a variável de similaridade de Blasius $\\eta = y\\sqrt{U/(\\nu x)}$ em x = %d mm e y = %d mm.", fmt2(U), nuMm2, xMm, yMm)
	ex := fmt.Sprintf("Substituindo comprimentos no SI, obtém-se $\\eta = %s$.", ans)
	return mkProblem(cid, "bt_blasius_similarity_eta", kp, q, ans, ex, meta("1", "dimensionless", "coordenada de similaridade não negativa", "coordenadas longitudinal e normal da placa plana", "região de similaridade da camada limite laminar sobre placa plana", "y = 0 dá eta = 0"), map[string]string{
		"U_ms":    fmt2(U),
		"y_mm":    strconv.Itoa(yMm),
		"x_mm":    strconv.Itoa(xMm),
		"nu_mm2s": strconv.Itoa(nuMm2),
	})
}

func genBlasiusKP2(cid string, kp int) generator.Problem {
	// Blasius wall shear: tau_w = 0.332 rho U^2 / sqrt(Re_x).
	rho := limit(700, 1300)
	uHund := limit(10, 2000)
	xMm := limit(1, 500)
	nuMm2 := limit(1, 500)
	U := float64(uHund) / 100.0
	ReX := U * float64(xMm) * 1000.0 / float64(nuMm2)
	tau := 0.332 * float64(rho) * U * U / math.Sqrt(ReX)
	ans := fmt3(tau)
	q := fmt.Sprintf("Usando a solução de Blasius para placa plana, calcule a tensão de cisalhamento na parede em Pa em x = %d mm para um fluido de densidade %d kg/m³, velocidade %s m/s e viscosidade cinemática %d mm²/s.", xMm, rho, fmt2(U), nuMm2)
	ex := fmt.Sprintf("O gradiente de Blasius na parede dá $\\tau_w = 0.332\\rho U^2/\\sqrt{Re_x}$; com $Re_x = %s$ isso é %s Pa.", fmt2(ReX), ans)
	return mkProblem(cid, "bt_blasius_wall_shear", kp, q, ans, ex, meta("Pa", "M L^-1 T^-2", "cisalhamento positivo na parede sobre o fluido", "coordenada x ao longo da placa plana na direção do escoamento", "camada limite laminar de Blasius com gradiente de pressão nulo", "x -> 0 aumenta o cisalhamento como x^-1/2"), map[string]string{
		"rho_kgm3": strconv.Itoa(rho),
		"U_ms":     fmt2(U),
		"x_mm":     strconv.Itoa(xMm),
		"nu_mm2s":  strconv.Itoa(nuMm2),
	})
}

func genBlasiusKP3(cid string, kp int) generator.Problem {
	// Laminar flat-plate drag per unit width: F_D' = 0.664 rho U^2 L / sqrt(Re_L).
	rho := limit(700, 1300)
	uHund := limit(10, 2000)
	lMm := limit(1, 1000)
	nuMm2 := limit(1, 500)
	U := float64(uHund) / 100.0
	L := float64(lMm) * 1e-3
	nu := float64(nuMm2) * 1e-6
	ReL := U * L / nu
	fd := 0.664 * float64(rho) * U * U * L / math.Sqrt(ReL)
	ans := fmt3(fd)
	q := fmt.Sprintf("Uma placa plana de comprimento %d mm está alinhada com um escoamento de densidade %d kg/m³, velocidade %s m/s e viscosidade cinemática %d mm²/s. Usando o resultado de arrasto laminar de Blasius, calcule a força de arrasto total por unidade de largura em N/m.", lMm, rho, fmt2(U), nuMm2)
	ex := fmt.Sprintf("Com $Re_L = %s$, o arrasto integrado é $F_D' = 0.664\\rho U^2 L/\\sqrt{Re_L} = %s$ N/m.", fmt2(ReL), ans)
	return mkProblem(cid, "bt_blasius_plate_drag", kp, q, ans, ex, meta("N/m", "M T^-2", "arrasto positivo ao longo do escoamento", "placa plana de comprimento L alinhada com a corrente", "camada limite laminar de Blasius sobre ambas as superfícies da placa", "L -> 0 dá arrasto nulo"), map[string]string{
		"rho_kgm3": strconv.Itoa(rho),
		"U_ms":     fmt2(U),
		"L_mm":     strconv.Itoa(lMm),
		"nu_mm2s":  strconv.Itoa(nuMm2),
	})
}

// 45. fluids.bt.separation_drag

func genSeparationKP1(cid string, kp int) generator.Problem {
	// Adverse pressure gradient from Euler: dp/dx = -rho U dU/dx.
	rho := limit(700, 1300)
	uHund := limit(100, 2000)
	duHund := limit(-500, 500)
	U := float64(uHund) / 100.0
	dudx := float64(duHund) / 100.0
	dpdx := -float64(rho) * U * dudx
	ans := fmt2(dpdx)
	q := fmt.Sprintf("Ao longo de uma linha de corrente de um difusor, um fluido de densidade %d kg/m³ se move a %s m/s e desacelera com $dU/dx = %s$ 1/s. Calcule o gradiente de pressão $dp/dx$ em Pa/m a partir da equação da linha de corrente invíscida; um valor positivo é adverso.", rho, fmt2(U), fmt2(dudx))
	ex := fmt.Sprintf("A equação de Euler ao longo da linha de corrente dá $dp/dx = -\\rho U\\,dU/dx = %s$ Pa/m.", ans)
	return mkProblem(cid, "bt_separation_adverse_gradient", kp, q, ans, ex, meta("Pa/m", "M L^-2 T^-2", "gradiente de pressão adverso positivo", "coordenada na direção do escoamento em um difusor", "escoamento externo estacionário não viscoso ao longo de uma linha de corrente", "dU/dx = 0 dá gradiente nulo"), map[string]string{
		"rho_kgm3":  strconv.Itoa(rho),
		"U_ms":      fmt2(U),
		"dUdx_invs": fmt2(dudx),
	})
}

func genSeparationKP2(cid string, kp int) generator.Problem {
	// Drag from coefficient: F = 0.5 rho U^2 C_D A, A = pi d^2/4.
	rho := limit(700, 1300)
	uHund := limit(100, 2000)
	dMm := limit(5, 300)
	cdHund := limit(20, 150)
	U := float64(uHund) / 100.0
	d := float64(dMm) / 1000.0
	cd := float64(cdHund) / 100.0
	F := 0.5 * float64(rho) * U * U * cd * math.Pi * d * d / 4.0
	ans := fmt4(F)
	q := fmt.Sprintf("Uma esfera de diâmetro %d mm com coeficiente de arrasto %s se move através de um fluido de densidade %d kg/m³ a %s m/s. Calcule a força de arrasto em N.", dMm, fmt2(cd), rho, fmt2(U))
	ex := fmt.Sprintf("A área frontal é $A = \\pi d^2/4$, então $F = \\frac{1}{2}\\rho U^2 C_D A = %s$ N.", ans)
	return mkProblem(cid, "bt_separation_drag_force", kp, q, ans, ex, meta("N", "M L T^-2", "arrasto positivo oposto ao movimento", "esfera de diâmetro d em escoamento uniforme", "escoamento incompressível com coeficiente de arrasto especificado", "U = 0 dá arrasto nulo"), map[string]string{
		"rho_kgm3": strconv.Itoa(rho),
		"U_ms":     fmt2(U),
		"d_mm":     strconv.Itoa(dMm),
		"CD":       fmt2(cd),
	})
}

func genSeparationKP3(cid string, kp int) generator.Problem {
	// Wake momentum deficit drag per span: F_D' = rho U^2 theta.
	rho := limit(700, 1300)
	uHund := limit(100, 3000)
	thetaMm := limit(1, 100)
	U := float64(uHund) / 100.0
	theta := float64(thetaMm) / 1000.0
	fd := float64(rho) * U * U * theta
	ans := fmt2(fd)
	q := fmt.Sprintf("Uma esteira separada atrás de um corpo em escoamento de densidade %d kg/m³ e velocidade %s m/s tem espessura de momento %d mm. Calcule a força de arrasto por unidade de envergadura em N/m.", rho, fmt2(U), thetaMm)
	ex := fmt.Sprintf("Integrando o momento através da esteira obtém-se $F_D' = \\rho U^2\\theta = %s$ N/m.", ans)
	return mkProblem(cid, "bt_separation_momentum_deficit", kp, q, ans, ex, meta("N/m", "M T^-2", "arrasto positivo ao longo do escoamento", "espessura de momento transversal da esteira", "esteira estacionária com variação de pressão estática desprezível", "theta -> 0 dá arrasto nulo"), map[string]string{
		"rho_kgm3": strconv.Itoa(rho),
		"U_ms":     fmt2(U),
		"theta_mm": strconv.Itoa(thetaMm),
	})
}

// 46. fluids.bt.hydrodynamic_stability

func genStabilityKP1(cid string, kp int) generator.Problem {
	// Normal-mode amplification A = A0 exp(sigma t).
	a0Um := limit(1, 500)
	sigmaHund := limit(1, 200)
	tHund := limit(1, 300)
	sigma := float64(sigmaHund) / 100.0
	t := float64(tHund) / 100.0
	a := float64(a0Um) * math.Exp(sigma*t)
	ans := fmt2(a)
	q := fmt.Sprintf("Um modo de instabilidade linear tem amplitude inicial %d micrômetros e taxa de crescimento temporal %s 1/s. Calcule sua amplitude em micrômetros após %s s sob crescimento de modo normal $A = A_0 e^{\\sigma t}$.", a0Um, fmt2(sigma), fmt2(t))
	ex := fmt.Sprintf("O crescimento exponencial de modo normal dá $A = A_0 e^{\\sigma t} = %s$ micrômetros.", ans)
	return mkProblem(cid, "bt_stability_normal_growth", kp, q, ans, ex, meta("um", "L", "amplitude positiva", "perturbação temporal de modo normal", "distúrbio linearizado de pequena amplitude com taxa de crescimento constante", "t = 0 recupera a amplitude inicial"), map[string]string{
		"A0_um":      strconv.Itoa(a0Um),
		"sigma_invs": fmt2(sigma),
		"t_s":        fmt2(t),
	})
}

func genStabilityKP2(cid string, kp int) generator.Problem {
	// Temporal growth rate from complex phase speed: omega_i = k c_i.
	k := limit(1, 500)
	crHund := limit(10, 2000)
	ciHund := limit(1, 200)
	cr := float64(crHund) / 100.0
	ci := float64(ciHund) / 100.0
	growth := float64(k) * ci
	ans := fmt2(growth)
	q := fmt.Sprintf("Um distúrbio de modo normal tem número de onda na direção do escoamento %d 1/m e velocidade de fase complexa $c = %s + i(%s)$ m/s. Calcule a taxa de crescimento temporal $\\omega_i = k c_i$ em 1/s.", k, fmt2(cr), fmt2(ci))
	ex := fmt.Sprintf("A parte imaginária da relação de dispersão é $\\omega_i = k c_i = %d \\times %s = %s$ 1/s.", k, fmt2(ci), ans)
	return mkProblem(cid, "bt_stability_growth_rate", kp, q, ans, ex, meta("s^-1", "T^-1", "taxa de crescimento positiva para modo instável", "modo de Fourier na direção do escoamento com velocidade de fase complexa", "estabilidade linear de escoamento de cisalhamento paralelo em modos normais", "velocidade de fase imaginária nula dá um modo neutro"), map[string]string{
		"k_invm": strconv.Itoa(k),
		"c_r_ms": fmt2(cr),
		"c_i_ms": fmt2(ci),
	})
}

func genStabilityKP3(cid string, kp int) generator.Problem {
	// Rayleigh inflection point for U = a y + b y^2 + c y^3: U''=0 gives y=-b/(3c).
	aHund := limit(1, 100)
	bHund := limit(-200, 200)
	cHund := limit(1, 100)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	c := float64(cHund) / 100.0
	y := -b / (3.0 * c)
	ans := fmt3(y)
	q := fmt.Sprintf("Um escoamento de cisalhamento plano tem perfil de velocidade $U(y) = %s y + %s y^2 + %s y^3$ com y em m e U em m/s. Usando o critério do ponto de inflexão de Rayleigh $U''(y) = 0$, localize o ponto de inflexão em m.", fmt2(a), fmt2(b), fmt2(c))
	ex := fmt.Sprintf("Derivando duas vezes obtém-se $U'' = 2b + 6cy$, então o ponto de inflexão está em $y = -b/(3c) = %s$ m.", ans)
	return mkProblem(cid, "bt_stability_inflection_point", kp, q, ans, ex, meta("m", "L", "localização transversal com sinal", "escoamento de cisalhamento paralelo com coordenada transversal y", "critério de estabilidade de Rayleigh não viscoso para um perfil monotônico", "b = 0 coloca a inflexão em y = 0"), map[string]string{
		"a_invs":   fmt2(a),
		"b_invms":  fmt2(b),
		"c_invm2s": fmt2(c),
	})
}

// 47. fluids.bt.compressible_isentropic

func genCompressibleKP1(cid string, kp int) generator.Problem {
	// Speed of sound c = sqrt(gamma R T).
	gammaHund := limit(120, 167)
	rGas := limit(200, 600)
	tK := limit(200, 800)
	gamma := float64(gammaHund) / 100.0
	c := math.Sqrt(gamma * float64(rGas) * float64(tK))
	ans := fmt2(c)
	q := fmt.Sprintf("Um gás ideal tem razão de calores específicos %s, constante do gás %d J/(kg K) e temperatura %d K. Calcule sua velocidade do som em m/s a partir de $c = \\sqrt{\\gamma R T}$.", fmt2(gamma), rGas, tK)
	ex := fmt.Sprintf("Avaliar $\\sqrt{\\gamma R T}$ resulta em %s m/s.", ans)
	return mkProblem(cid, "bt_compressible_sound_speed", kp, q, ans, ex, meta("m/s", "L T^-1", "velocidade do som positiva", "gás ideal em repouso à temperatura T", "gás caloricamente perfeito com perturbações isentrópicas", "T -> 0 resulta em c -> 0"), map[string]string{
		"gamma":  fmt2(gamma),
		"R_JkgK": strconv.Itoa(rGas),
		"T_K":    strconv.Itoa(tK),
	})
}

func genCompressibleKP2(cid string, kp int) generator.Problem {
	// Isentropic stagnation temperature T0 = T (1 + (gamma-1)/2 M^2).
	tK := limit(200, 1000)
	mHund := limit(10, 300)
	gammaHund := limit(120, 167)
	gamma := float64(gammaHund) / 100.0
	mach := float64(mHund) / 100.0
	t0 := float64(tK) * (1.0 + 0.5*(gamma-1.0)*mach*mach)
	ans := fmt2(t0)
	q := fmt.Sprintf("Ar a %d K escoa isentropicamente a Mach %s com razão de calores específicos %s. Calcule a temperatura de estagnação em K.", tK, fmt2(mach), fmt2(gamma))
	ex := fmt.Sprintf("A relação isentrópica de estagnação resulta em $T_0 = T[1 + (\\gamma-1)M^2/2] = %s$ K.", ans)
	return mkProblem(cid, "bt_compressible_stagnation_temperature", kp, q, ans, ex, meta("K", "Theta", "temperatura absoluta positiva", "ponto de estagnação na linha de corrente", "desaceleração isentrópica de gás caloricamente perfeito", "M = 0 resulta em T0 = T"), map[string]string{
		"T_K":   strconv.Itoa(tK),
		"M":     fmt2(mach),
		"gamma": fmt2(gamma),
	})
}

func genCompressibleKP3(cid string, kp int) generator.Problem {
	// Isentropic stagnation pressure p0 = p (1 + (gamma-1)/2 M^2)^(gamma/(gamma-1)).
	pKPa := limit(20, 500)
	mHund := limit(10, 300)
	gammaHund := limit(120, 167)
	gamma := float64(gammaHund) / 100.0
	mach := float64(mHund) / 100.0
	p0 := float64(pKPa) * math.Pow(1.0+0.5*(gamma-1.0)*mach*mach, gamma/(gamma-1.0))
	ans := fmt2(p0)
	q := fmt.Sprintf("Um gás a %d kPa escoa isentropicamente a Mach %s com razão de calores específicos %s. Calcule a pressão de estagnação em kPa.", pKPa, fmt2(mach), fmt2(gamma))
	ex := fmt.Sprintf("A relação isentrópica resulta em $p_0 = p[1 + (\\gamma-1)M^2/2]^{\\gamma/(\\gamma-1)} = %s$ kPa.", ans)
	return mkProblem(cid, "bt_compressible_stagnation_pressure", kp, q, ans, ex, meta("kPa", "M L^-1 T^-2", "pressão de estagnação absoluta positiva", "ponto de estagnação na linha de corrente", "escoamento isentrópico de gás perfeito", "M = 0 resulta em p0 = p"), map[string]string{
		"p_kPa": strconv.Itoa(pKPa),
		"M":     fmt2(mach),
		"gamma": fmt2(gamma),
	})
}

// 48. fluids.bt.normal_shocks

func genShocksKP1(cid string, kp int) generator.Problem {
	// Normal shock downstream Mach number relation.
	m1Hund := limit(105, 500)
	gammaHund := limit(120, 167)
	gamma := float64(gammaHund) / 100.0
	m1 := float64(m1Hund) / 100.0
	m2Sq := (1.0 + 0.5*(gamma-1.0)*m1*m1) / (gamma*m1*m1 - 0.5*(gamma-1.0))
	m2 := math.Sqrt(m2Sq)
	ans := fmt3(m2)
	q := fmt.Sprintf("Uma onda de choque normal se estabelece em um gás com razão de calores específicos %s. O número de Mach a montante é %s. Calcule o número de Mach a jusante $M_2$ a partir das relações de Rankine-Hugoniot.", fmt2(gamma), fmt2(m1))
	ex := fmt.Sprintf("A relação de choque normal resulta em $M_2^2 = [1 + (\\gamma-1)M_1^2/2]/[\\gamma M_1^2 - (\\gamma-1)/2]$, logo $M_2 = %s$.", ans)
	return mkProblem(cid, "bt_shocks_downstream_mach", kp, q, ans, ex, meta("1", "dimensionless", "número de Mach a jusante positivo", "onda de choque normal em escoamento unidimensional", "choque normal estacionário de gás ideal com M1 > 1", "M1 -> 1 resulta em M2 -> 1"), map[string]string{
		"M1":    fmt2(m1),
		"gamma": fmt2(gamma),
	})
}

func genShocksKP2(cid string, kp int) generator.Problem {
	// Normal shock pressure ratio p2 = p1 [1 + 2 gamma/(gamma+1)(M1^2 - 1)].
	p1 := limit(50, 500)
	m1Hund := limit(105, 500)
	gammaHund := limit(120, 167)
	gamma := float64(gammaHund) / 100.0
	m1 := float64(m1Hund) / 100.0
	ratio := 1.0 + 2.0*gamma/(gamma+1.0)*(m1*m1-1.0)
	p2 := float64(p1) * ratio
	ans := fmt2(p2)
	q := fmt.Sprintf("Ar com razão de calores específicos %s passa por uma onda de choque normal a partir de pressão a montante de %d kPa a Mach %s. Calcule a pressão estática a jusante em kPa.", fmt2(gamma), p1, fmt2(m1))
	ex := fmt.Sprintf("A razão de pressões de Rankine-Hugoniot é $p_2/p_1 = 1 + 2\\gamma(M_1^2-1)/(\\gamma+1) = %s$, resultando em $p_2 = %s$ kPa.", fmt2(ratio), ans)
	return mkProblem(cid, "bt_shocks_pressure_ratio", kp, q, ans, ex, meta("kPa", "M L^-1 T^-2", "aumento positivo de pressão estática", "onda de choque normal em escoamento unidimensional", "onda de choque normal estacionária de gás ideal", "M1 = 1 resulta em p2 = p1"), map[string]string{
		"p1_kPa": strconv.Itoa(p1),
		"M1":     fmt2(m1),
		"gamma":  fmt2(gamma),
	})
}

func genShocksKP3(cid string, kp int) generator.Problem {
	// Entropy rise across normal shock: ds = cp ln(T2/T1) - R ln(p2/p1).
	m1Hund := limit(105, 500)
	gammaHund := limit(120, 167)
	gamma := float64(gammaHund) / 100.0
	m1 := float64(m1Hund) / 100.0
	rGas := 287.0
	cp := gamma * rGas / (gamma - 1.0)
	pr := 1.0 + 2.0*gamma/(gamma+1.0)*(m1*m1-1.0)
	dr := (gamma + 1.0) * m1 * m1 / ((gamma-1.0)*m1*m1 + 2.0)
	tr := pr / dr
	ds := cp*math.Log(tr) - rGas*math.Log(pr)
	ans := fmt2(ds)
	q := fmt.Sprintf("Uma onda de choque normal em ar com razão de calores específicos %s tem número de Mach a montante %s. Usando $R = 287$ J/(kg K), calcule o aumento de entropia específica através do choque em J/(kg K).", fmt2(gamma), fmt2(m1))
	ex := fmt.Sprintf("As razões de densidade e pressão de Rankine-Hugoniot resultam em razão de temperaturas %s, e $\\Delta s = c_p\\ln(T_2/T_1) - R\\ln(p_2/p_1) = %s$ J/(kg K).", fmt2(tr), ans)
	return mkProblem(cid, "bt_shocks_entropy_rise", kp, q, ans, ex, meta("J/(kg K)", "L² T^-2 Theta^-1", "aumento positivo de entropia para M1 > 1", "onda de choque normal com estados uniformes a montante e a jusante", "choque adiabático de gás ideal satisfazendo a segunda lei", "M1 -> 1 dá aumento de entropia zero"), map[string]string{
		"M1":    fmt2(m1),
		"gamma": fmt2(gamma),
	})
}

// 49. fluids.bt.reynolds_averaging

func genReynoldsAvgKP1(cid string, kp int) generator.Problem {
	// u_rms = U Tu/100.
	uHund := limit(100, 5000)
	tuTenth := limit(1, 500)
	U := float64(uHund) / 100.0
	tu := float64(tuTenth) / 10.0
	urms := U * tu / 100.0
	ans := fmt4(urms)
	q := fmt.Sprintf("Um escoamento turbulento tem velocidade média %s m/s e intensidade de turbulência %s por cento. Calcule a flutuação de velocidade quadrática média $u_{rms} = TU_m/100$ em m/s.", fmt2(U), fmt2(tu))
	ex := fmt.Sprintf("A decomposição de Reynolds escreve $u = \\bar u + u'$, e a intensidade de turbulência dá $u_{rms} = U(Tu/100) = %s$ m/s.", ans)
	return mkProblem(cid, "bt_reynolds_avg_rms_velocity", kp, q, ans, ex, meta("m/s", "L T^-1", "magnitude de flutuação positiva", "média temporal euleriana da velocidade em um ponto", "escoamento turbulento estacionário com decomposição de Reynolds", "Tu = 0 dá flutuação zero"), map[string]string{
		"U_ms":   fmt2(U),
		"Tu_pct": fmt2(tu),
	})
}

func genReynoldsAvgKP2(cid string, kp int) generator.Problem {
	// Reynolds shear stress magnitude = rho R_uv u_rms v_rms.
	rho := limit(800, 1300)
	uHund := limit(1, 200)
	vHund := limit(1, 200)
	rHund := limit(10, 90)
	uRms := float64(uHund) / 100.0
	vRms := float64(vHund) / 100.0
	rCorr := float64(rHund) / 100.0
	tau := float64(rho) * rCorr * uRms * vRms
	ans := fmt3(tau)
	q := fmt.Sprintf("Em um escoamento turbulento de cisalhamento com densidade %d kg/m³, as flutuações de velocidade têm valores rms %s m/s e %s m/s com coeficiente de correlação %s. Calcule a magnitude da tensão de cisalhamento de Reynolds $-\\rho\\langle u'v'\\rangle$ em Pa.", rho, fmt2(uRms), fmt2(vRms), fmt2(rCorr))
	ex := fmt.Sprintf("A covariância é $\\langle u'v'\\rangle = R_{uv} u_{rms} v_{rms}$, então a magnitude da tensão de Reynolds é %s Pa.", ans)
	return mkProblem(cid, "bt_reynolds_avg_shear_stress", kp, q, ans, ex, meta("Pa", "M L^-1 T^-2", "magnitude de tensão de Reynolds positiva", "escoamento turbulento de cisalhamento estatisticamente estacionário", "Navier-Stokes com média de Reynolds e densidade isotrópica", "correlação zero dá tensão de Reynolds zero"), map[string]string{
		"rho_kgm3": strconv.Itoa(rho),
		"u_rms_ms": fmt2(uRms),
		"v_rms_ms": fmt2(vRms),
		"R_uv":     fmt2(rCorr),
	})
}

func genReynoldsAvgKP3(cid string, kp int) generator.Problem {
	// Turbulent kinetic energy per mass k = 0.5 (u^2+v^2+w^2).
	uHund := limit(1, 500)
	vHund := limit(1, 500)
	wHund := limit(1, 500)
	u := float64(uHund) / 100.0
	v := float64(vHund) / 100.0
	w := float64(wHund) / 100.0
	k := 0.5 * (u*u + v*v + w*w)
	ans := fmt4(k)
	q := fmt.Sprintf("Um escoamento turbulento tem componentes rms de flutuação %s m/s, %s m/s e %s m/s ao longo de x, y e z. Calcule a energia cinética turbulenta por unidade de massa $k = \\frac{1}{2}(\\overline{u'^2}+\\overline{v'^2}+\\overline{w'^2})$ em m²/s².", fmt2(u), fmt2(v), fmt2(w))
	ex := fmt.Sprintf("Somando metade das flutuações quadráticas médias, obtém-se $k = %s$ m²/s².", ans)
	return mkProblem(cid, "bt_reynolds_avg_tke", kp, q, ans, ex, meta("m²/s²", "L² T^-2", "energia cinética turbulenta não negativa", "estatísticas de flutuação de velocidade de três componentes", "escoamento turbulento estatisticamente homogêneo com flutuações médias nulas", "todos os rms zero dão TKE zero"), map[string]string{
		"u_rms_ms": fmt2(u),
		"v_rms_ms": fmt2(v),
		"w_rms_ms": fmt2(w),
	})
}

// 50. fluids.bt.kolmogorov_cascade

func genKolmogorovKP1(cid string, kp int) generator.Problem {
	// Kolmogorov length eta = (nu^3/eps)^(1/4), in mm.
	nuHund := limit(1, 1000)
	epsMilli := limit(1, 100000)
	nu := float64(nuHund) * 1e-8 // mm^2/s to m^2/s
	eps := float64(epsMilli) / 1000.0
	etaMm := math.Pow(nu*nu*nu/eps, 0.25) * 1000.0
	ans := fmt4(etaMm)
	q := fmt.Sprintf("Um escoamento turbulento tem viscosidade cinemática %s mm²/s e taxa de dissipação %s m²/s³. Calcule a escala de comprimento de Kolmogorov $\\eta = (\\nu^3/\\varepsilon)^{1/4}$ em mm.", fmt2(float64(nuHund)/100.0), fmt3(eps))
	ex := fmt.Sprintf("Convertendo a viscosidade para SI e avaliando $(\\nu^3/\\varepsilon)^{1/4}$, obtém-se %s mm.", ans)
	return mkProblem(cid, "bt_kolmogorov_dissipation_scale", kp, q, ans, ex, meta("mm", "L", "escala de comprimento de dissipação positiva", "turbulência homogênea isotrópica", "turbulência plenamente desenvolvida de alto número de Reynolds com isotropia local", "eps -> infinito dá eta -> 0"), map[string]string{
		"nu_mm2s":  fmt2(float64(nuHund) / 100.0),
		"eps_m2s3": fmt3(eps),
	})
}

func genKolmogorovKP2(cid string, kp int) generator.Problem {
	// Inertial-range energy spectrum E(k) = 1.5 eps^(2/3) k^(-5/3).
	epsHund := limit(10, 10000)
	k := limit(1, 100)
	eps := float64(epsHund) / 100.0
	Ek := 1.5 * math.Pow(eps, 2.0/3.0) * math.Pow(float64(k), -5.0/3.0)
	ans := fmt4(Ek)
	q := fmt.Sprintf("Na subfaixa inercial, um escoamento turbulento tem taxa de dissipação %s m²/s³. Usando o espectro de Kolmogorov $E(k) = 1.5\\varepsilon^{2/3}k^{-5/3}$, calcule E(k) em m³/s² no número de onda %d 1/m.", fmt2(eps), k)
	ex := fmt.Sprintf("Avaliando o espectro de Kolmogorov dos cinco terços, obtém-se $E(k) = %s$ m³/s².", ans)
	return mkProblem(cid, "bt_kolmogorov_energy_spectrum", kp, q, ans, ex, meta("m³/s²", "L³ T^-2", "densidade espectral de energia positiva", "número de onda de Fourier k na faixa inercial", "turbulência homogênea isotrópica com constante de Kolmogorov 1.5", "k -> infinito dá E -> 0"), map[string]string{
		"eps_m2s3": fmt2(eps),
		"k_invm":   strconv.Itoa(k),
	})
}

func genKolmogorovKP3(cid string, kp int) generator.Problem {
	// Kolmogorov velocity scale u_eta = (nu eps)^(1/4), in mm/s.
	nuHund := limit(1, 1000)
	epsHund := limit(10, 10000)
	nuMm2 := float64(nuHund) / 100.0
	eps := float64(epsHund) / 100.0
	nu := nuMm2 * 1e-6
	uEtaMm := math.Pow(nu*eps, 0.25) * 1000.0
	ans := fmt2(uEtaMm)
	q := fmt.Sprintf("Um escoamento turbulento tem viscosidade cinemática %s mm²/s e taxa de dissipação %s m²/s³. Calcule a escala de velocidade de Kolmogorov $u_\\eta = (\\nu\\varepsilon)^{1/4}$ em mm/s.", fmt2(nuMm2), fmt2(eps))
	ex := fmt.Sprintf("Avaliando $(\\nu\\varepsilon)^{1/4}$ em SI e convertendo para mm/s, obtém-se %s mm/s.", ans)
	return mkProblem(cid, "bt_kolmogorov_velocity_scale", kp, q, ans, ex, meta("mm/s", "L T^-1", "velocidade de microescala positiva", "faixa de dissipação de Kolmogorov", "turbulência localmente isotrópica com taxa de dissipação constante", "taxa de dissipação tendendo a zero resulta em velocidade de microescala nula"), map[string]string{
		"nu_mm2s":  fmt2(nuMm2),
		"eps_m2s3": fmt2(eps),
	})
}
