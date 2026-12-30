package continuumfluids

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

const (
	boltzmann = 1.380649e-23 // J/K
	gasAir    = 287.0        // J/(kg K)
	gravity   = 9.81         // m/s^2
)

// 1. fluids.kin.continuum_hypothesis

func genContinuumKP1(cid string, kp int) generator.Problem {
	// Mean free path lambda = k_B T / (sqrt(2) pi d^2 p).
	dHund := limit(150, 450)
	dStr := fmt2(float64(dHund) / 100.0)
	pKPa := limit(1, 200)
	tK := limit(200, 800)
	d := float64(dHund) * 1e-11 // hundredth of nm in m
	p := float64(pKPa) * 1e3
	lambdaNm := boltzmann * float64(tK) / (math.Sqrt2 * math.Pi * d * d * p) * 1e9
	ans := fmt2(lambdaNm)
	q := fmt.Sprintf("Um gás com diâmetro molecular %s nm está a %d K e %d kPa. Usando $\\lambda = k_B T / (\\sqrt{2}\\pi d^2 p)$, calcule seu caminho livre médio em nm. Arredonde para duas casas decimais.", dStr, tK, pKPa)
	ex := fmt.Sprintf("Com $d = %s\\times 10^{-9}\\text{ m}$ e $p = %d\\times 10^3\\text{ Pa}$, o caminho livre médio da teoria cinética resulta em %s nm.", dStr, pKPa, ans)
	return mkProblem(cid, "kin_continuum_mean_free_path", kp, q, ans, ex, meta("nm", "L", "comprimento de percurso positivo", "gás homogêneo em repouso", "gás diluído em equilíbrio com d << espaçamento médio", "p -> infinito resulta em lambda -> 0"), map[string]string{
		"d_nm":  dStr,
		"T_K":   strconv.Itoa(tK),
		"p_kPa": strconv.Itoa(pKPa),
	})
}

func genContinuumKP2(cid string, kp int) generator.Problem {
	// Knudsen number Kn = lambda / L.
	lambdaNm := limit(50, 500)
	lengthUm := limit(10, 500)
	kn := float64(lambdaNm) * 1e-9 / (float64(lengthUm) * 1e-6)
	ans := fmt4(kn)
	q := fmt.Sprintf("Um gás rarefeito tem caminho livre médio de %d nm e escoa por um microdispositivo de comprimento característico %d micrômetros. Calcule o número de Knudsen. Arredonde para quatro casas decimais.", lambdaNm, lengthUm)
	ex := fmt.Sprintf("Converta ambos os comprimentos para metros, então $Kn = \\lambda / L = (%d\\times 10^{-9}) / (%d\\times 10^{-6}) = %s$.", lambdaNm, lengthUm, ans)
	return mkProblem(cid, "kin_continuum_knudsen", kp, q, ans, ex, meta("1", "dimensionless", "número de Knudsen positivo", "escala de comprimento gás-superfície", "Kn < 0,1 regime de contínuo a escorregamento", "L -> infinito resulta em Kn -> 0 limite do contínuo"), map[string]string{
		"lambda_nm": strconv.Itoa(lambdaNm),
		"L_um":      strconv.Itoa(lengthUm),
	})
}

func genContinuumKP3(cid string, kp int) generator.Problem {
	// Continuum breakdown pressure p = k_B T / (sqrt(2) pi d^2 Kn_c L).
	dHund := limit(150, 450)
	dStr := fmt2(float64(dHund) / 100.0)
	tK := limit(200, 800)
	lMm := limit(1, 200)
	knStrs := []string{"0.001", "0.010", "0.100"}
	knStr := knStrs[limit(0, len(knStrs)-1)]
	var kn float64
	fmt.Sscanf(knStr, "%f", &kn)
	d := float64(dHund) * 1e-11
	pPa := boltzmann * float64(tK) / (math.Sqrt2 * math.Pi * d * d * kn * float64(lMm) * 1e-3)
	ans := fmt2(pPa)
	q := fmt.Sprintf("Um gás com diâmetro molecular %s nm está a %d K próximo a uma superfície de comprimento %d mm. Calcule a pressão em Pa na qual o número de Knudsen atinge %s. Arredonde para duas casas decimais.", dStr, tK, lMm, knStr)
	ex := fmt.Sprintf("Reorganize a relação do caminho livre médio para obter $p = k_B T / (\\sqrt{2}\\pi d^2 Kn L)$, que resulta em %s Pa em $Kn = %s$.", ans, knStr)
	return mkProblem(cid, "kin_continuum_breakdown_pressure", kp, q, ans, ex, meta("Pa", "M L^-1 T^-2", "pressão absoluta positiva", "escala de comprimento gás-superfície", "ruptura do contínuo no Kn prescrito", "Kn -> 0 resulta em p -> infinito"), map[string]string{
		"d_nm":    dStr,
		"T_K":     strconv.Itoa(tK),
		"L_mm":    strconv.Itoa(lMm),
		"Kn_crit": knStr,
	})
}

// 2. fluids.kin.lagrangian_eulerian

func genLagEulerKP1(cid string, kp int) generator.Problem {
	// Linear steady velocity field u = U0 + c x, Lagrangian path x(t).
	x0Hund := limit(50, 1000)
	u0 := limit(1, 50)
	cHund := limit(1, 100)
	tHund := limit(10, 500)
	x0 := float64(x0Hund) / 100.0
	u0f := float64(u0)
	c := float64(cHund) / 100.0
	t := float64(tHund) / 100.0
	x := (x0+u0f/c)*math.Exp(c*t) - u0f/c
	ans := fmt3(x)
	q := fmt.Sprintf("Uma partícula parte da posição %s m em um campo de velocidade unidimensional $u(x) = %d + %s x$ com x em m e u em m/s. Calcule sua posição lagrangiana em t = %s s.", fmt2(x0), u0, fmt2(c), fmt2(t))
	ex := fmt.Sprintf("Resolver $dx/dt = U_0 + c x$ com $x(0) = x_0$ dá $x(t) = (x_0 + U_0/c)e^{ct} - U_0/c$, o que resulta em %s m.", ans)
	return mkProblem(cid, "kin_lagrangian_linear_path", kp, q, ans, ex, meta("m", "L", "deslocamento positivo a jusante", "coordenada material unidimensional", "campo de velocidade linear estacionário com taxa de estiramento constante", "c -> 0 recupera x = x0 + U0 t"), map[string]string{
		"x0_m":  fmt2(x0),
		"U0_ms": strconv.Itoa(u0),
		"c_s":   fmt2(c),
		"t_s":   fmt2(t),
	})
}

func genLagEulerKP2(cid string, kp int) generator.Problem {
	// Eulerian velocity field u = a x + b evaluated at a point.
	aHund := limit(1, 100)
	b := limit(1, 100)
	xTenth := limit(5, 500)
	a := float64(aHund) / 100.0
	x := float64(xTenth) / 10.0
	u := a*x + float64(b)
	ans := fmt2(u)
	q := fmt.Sprintf("Um campo de velocidade euleriano estacionário é $u(x) = %s x + %d$ com x em m e u em m/s. Calcule a velocidade do fluido em x = %s m.", fmt2(a), b, fmt2(x))
	ex := fmt.Sprintf("Avalie o campo euleriano diretamente no ponto indicado: $u(%s) = %s \\times %s + %d = %s$ m/s.", fmt2(x), fmt2(a), fmt2(x), b, ans)
	return mkProblem(cid, "kin_eulerian_field_value", kp, q, ans, ex, meta("m/s", "L T^-1", "positiva ao longo de x", "coordenada euleriana x unidimensional", "campo de velocidade suave e estacionário", "x -> 0 dá u -> b"), map[string]string{
		"a_inv_s": fmt2(a),
		"b_ms":    strconv.Itoa(b),
		"x_m":     fmt2(x),
	})
}

func genLagEulerKP3(cid string, kp int) generator.Problem {
	// Mapping x = X (1 + c t), Eulerian velocity u = c x / (1 + c t).
	cHund := limit(1, 100)
	tHund := limit(5, 500)
	xTenth := limit(5, 1000)
	c := float64(cHund) / 100.0
	t := float64(tHund) / 100.0
	x := float64(xTenth) / 10.0
	u := c * x / (1.0 + c*t)
	ans := fmt3(u)
	q := fmt.Sprintf("Uma deformação unidimensional mapeia rótulos materiais por $x(X,t) = X(1 + c t)$ com $c = %s$ 1/s no instante t = %s s. Calcule a velocidade euleriana na posição x = %s m.", fmt2(c), fmt2(t), fmt2(x))
	ex := fmt.Sprintf("A velocidade material é $u = cX = c x / (1 + c t) = %s \\times %s / (1 + %s \\times %s)$, que é igual a %s m/s.", fmt2(c), fmt2(x), fmt2(c), fmt2(t), ans)
	return mkProblem(cid, "kin_lagrangian_eulerian_map", kp, q, ans, ex, meta("m/s", "L T^-1", "positiva ao longo de x", "rótulo material X e coordenada espacial x", "alongamento afim homogêneo com c t > -1", "t -> 0 dá u -> c x"), map[string]string{
		"c_inv_s": fmt2(c),
		"t_s":     fmt2(t),
		"x_m":     fmt2(x),
	})
}

// 3. fluids.kin.material_derivative

func genMaterialKP1(cid string, kp int) generator.Problem {
	// Scalar field c = A x + B t advected by uniform speed U.
	a := limit(1, 50)
	b := limit(1, 100)
	u := limit(1, 50)
	dc := float64(b) + float64(u)*float64(a)
	ans := fmt2(dc)
	q := fmt.Sprintf("Um campo de concentração é $c(x,t) = %d x + %d t$ em kg/m³ com x em m e t em s. O fluido se move uniformemente a %d m/s ao longo de x. Calcule a derivada material Dc/Dt em kg/(m³ s).", a, b, u)
	ex := fmt.Sprintf("Para um campo escalar, a derivada material é $Dc/Dt = \\partial c/\\partial t + u\\,\\partial c/\\partial x = %d + (%d)(%d) = %s$ kg/(m³ s).", b, u, a, ans)
	return mkProblem(cid, "kin_material_scalar", kp, q, ans, ex, meta("kg m^-3 s^-1", "M L^-3 T^-1", "taxa positiva de aumento da concentração", "coordenadas eulerianas unidimensionais", "campo escalar suave com velocidade de advecção uniforme", "u -> 0 deixa a taxa local B"), map[string]string{
		"A":    strconv.Itoa(a),
		"B":    strconv.Itoa(b),
		"U_ms": strconv.Itoa(u),
	})
}

func genMaterialKP2(cid string, kp int) generator.Problem {
	// Convective acceleration for u = a x + b.
	aHund := limit(1, 100)
	b := limit(1, 100)
	xTenth := limit(5, 500)
	a := float64(aHund) / 100.0
	x := float64(xTenth) / 10.0
	acc := a * (a*x + float64(b))
	ans := fmt3(acc)
	q := fmt.Sprintf("Um campo de velocidade unidimensional estacionário é $u(x) = %s x + %d$ com u em m/s e x em m. Calcule a derivada material da velocidade em x = %s m, ou seja, a aceleração convectiva em m/s².", fmt2(a), b, fmt2(x))
	ex := fmt.Sprintf("A aceleração convectiva é $u\\,du/dx = (%s \\times %s + %d)(%s) = %s$ m/s².", fmt2(a), fmt2(x), b, fmt2(a), ans)
	return mkProblem(cid, "kin_convective_acceleration", kp, q, ans, ex, meta("m s^-2", "L T^-2", "positiva ao longo do x crescente", "coordenada euleriana unidimensional", "campo de velocidade suave e estacionário", "a -> 0 dá aceleração convectiva nula"), map[string]string{
		"a_inv_s": fmt2(a),
		"b_ms":    strconv.Itoa(b),
		"x_m":     fmt2(x),
	})
}

func genMaterialKP3(cid string, kp int) generator.Problem {
	// Stagnation flow u = (a x, -a y): acceleration magnitude a^2 sqrt(x^2+y^2).
	aHund := limit(1, 100)
	xTenth := limit(5, 500)
	yTenth := limit(5, 500)
	a := float64(aHund) / 100.0
	x := float64(xTenth) / 10.0
	y := float64(yTenth) / 10.0
	acc := a * a * math.Hypot(x, y)
	ans := fmt2(acc)
	q := fmt.Sprintf("Um escoamento de estagnação plano incompressível tem velocidade $u = (%s x,\\, -%s y)$ com x e y em m e u em m/s. Calcule o módulo da derivada material da velocidade em x = %s m e y = %s m.", fmt2(a), fmt2(a), fmt2(x), fmt2(y))
	ex := fmt.Sprintf("Cada componente satisfaz $Du_x/Dt = a^2 x$ e $Du_y/Dt = a^2 y$, então o módulo da aceleração é $a^2\\sqrt{x^2+y^2} = %s$ m/s².", ans)
	return mkProblem(cid, "kin_material_stagnation_accel", kp, q, ans, ex, meta("m s^-2", "L T^-2", "módulo da aceleração", "referencial euleriano cartesiano bidimensional", "escoamento de estagnação linear incompressível", "x = y = 0 dá aceleração nula"), map[string]string{
		"a_inv_s": fmt2(a),
		"x_m":     fmt2(x),
		"y_m":     fmt2(y),
	})
}

// 4. fluids.kin.streamlines_pathlines

func genStreamlineKP1(cid string, kp int) generator.Problem {
	// Steady planar flow u = U, v = a x + b: streamline y = y0 + a x^2/(2U) + b x/U.
	u := limit(1, 100)
	y0Cm := limit(1, 100)
	xTenth := limit(1, 200)
	aHund := limit(1, 100)
	bHund := limit(1, 100)
	U := float64(u)
	y0 := float64(y0Cm) / 100.0
	x := float64(xTenth) / 10.0
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	y := y0 + a*x*x/(2*U) + b*x/U
	ans := fmt3(y)
	q := fmt.Sprintf("Um escoamento bidimensional estacionário tem componentes de velocidade $u = %d$ m/s e $v = %s x + %s$ m/s com x em m. Calcule a coordenada y em m, em x = %s m, da linha de corrente que passa por y = %s m em x = 0.", u, fmt2(a), fmt2(b), fmt2(x), fmt2(y0))
	ex := fmt.Sprintf("Integre $dy/dx = v/u = (%s x + %s)/%d$ a partir do ponto inicial para obter $y = %s + %s x^2/(2U) + %s x/U = %s$ m.", fmt2(a), fmt2(b), u, fmt2(y0), fmt2(a), fmt2(b), ans)
	return mkProblem(cid, "kin_streamline_quadratic", kp, q, ans, ex, meta("m", "L", "coordenada transversal positiva para cima", "campo euleriano bidimensional estacionário", "escoamento plano estacionário com u não nulo", "a = b = 0 dá uma linha de corrente horizontal"), map[string]string{
		"U_ms":    strconv.Itoa(u),
		"y0_m":    fmt2(y0),
		"x_m":     fmt2(x),
		"a_inv_s": fmt2(a),
		"b_ms":    fmt2(b),
	})
}

func genStreamlineKP2(cid string, kp int) generator.Problem {
	// Unsteady uniform x speed U and oscillating v = V cos(omega t): pathline radius.
	u := limit(1, 50)
	v := limit(1, 50)
	omegaHund := limit(1, 100)
	tTenth := limit(1, 200)
	U := float64(u)
	V := float64(v)
	omega := float64(omegaHund) / 100.0
	t := float64(tTenth) / 10.0
	x := U * t
	y := V / omega * math.Sin(omega*t)
	r := math.Hypot(x, y)
	ans := fmt3(r)
	q := fmt.Sprintf("Uma partícula parte da origem em um escoamento não estacionário com $u = %d$ m/s e $v = %d\\cos(%s t)$ m/s, onde t está em s. Calcule a distância em m da origem ao longo de sua trajetória em t = %s s.", u, v, fmt2(omega), fmt2(t))
	ex := fmt.Sprintf("Integrando as componentes da velocidade ao longo da trajetória, obtém-se $x = Ut = %s$ m e $y = (V/\\omega)\\sin(\\omega t) = %s$ m, então a distância é %s m.", fmt2(x), fmt2(y), ans)
	return mkProblem(cid, "kin_pathline_unsteady", kp, q, ans, ex, meta("m", "L", "distância euclidiana positiva", "trajetória bidimensional não estacionária", "velocidade oscilatória espacialmente uniforme", "t -> 0 dá distância -> 0"), map[string]string{
		"U_ms":        strconv.Itoa(u),
		"V_ms":        strconv.Itoa(v),
		"omega_inv_s": fmt2(omega),
		"t_s":         fmt2(t),
	})
}

func genStreamlineKP3(cid string, kp int) generator.Problem {
	// Streakline in steady uniform flow: distance = sqrt(U^2+V^2)(t - tau).
	u := limit(1, 100)
	v := limit(1, 100)
	tau := limit(0, 500)
	dt := limit(1, 300)
	t := tau + dt
	dist := math.Hypot(float64(u), float64(v)) * float64(dt)
	ans := fmt3(dist)
	q := fmt.Sprintf("Em um escoamento uniforme estacionário $u = %d$ m/s e $v = %d$ m/s, corante é liberado continuamente na origem a partir de t = 0. Calcule a distância em m da origem da partícula de corante liberada em t = %d s, observada em t = %d s.", u, v, tau, t)
	ex := fmt.Sprintf("Uma partícula liberada no instante $\\tau$ viajou por $t - \\tau = %d$ s, então sua distância é $\\sqrt{U^2+V^2}(t-\\tau) = %s$ m.", dt, ans)
	return mkProblem(cid, "kin_streakline_distance", kp, q, ans, ex, meta("m", "L", "distância positiva a jusante", "escoamento uniforme estacionário bidimensional", "escoamento estacionário com liberação pontual contínua", "tau = t dá comprimento nulo da linha de emissão"), map[string]string{
		"U_ms":  strconv.Itoa(u),
		"V_ms":  strconv.Itoa(v),
		"t_s":   strconv.Itoa(t),
		"tau_s": strconv.Itoa(tau),
	})
}

// 5. fluids.kin.deformation_gradient

func genDeformationKP1(cid string, kp int) generator.Problem {
	// Material line stretch for F = [[a,b],[0,d]] and unit direction n.
	aHund := limit(50, 300)
	bHund := limit(-100, 100)
	dHund := limit(50, 300)
	thetaDeg := limit(0, 85)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	d := float64(dHund) / 100.0
	th := float64(thetaDeg) * math.Pi / 180.0
	stretch := math.Hypot(a*math.Cos(th)+b*math.Sin(th), d*math.Sin(th))
	ans := fmt3(stretch)
	q := fmt.Sprintf("Uma deformação planar homogênea tem gradiente de deformação $F = [[%s, %s], [0, %s]]$. Calcule o estiramento de uma linha material cuja direção unitária inicial faz %d graus com o eixo x.", fmt2(a), fmt2(b), fmt2(d), thetaDeg)
	ex := fmt.Sprintf("Aplique $F$ a $n = (\\cos\\theta, \\sin\\theta)$ e tome a norma: $|Fn| = \\sqrt{(%s\\cos\\theta + %s\\sin\\theta)^2 + (%s\\sin\\theta)^2} = %s$.", fmt2(a), fmt2(b), fmt2(d), ans)
	return mkProblem(cid, "kin_deformation_line_stretch", kp, q, ans, ex, meta("1", "dimensionless", "razão de estiramento positiva", "referencial material cartesiano bidimensional", "deformação linear homogênea com det F > 0", "F = I dá estiramento unitário"), map[string]string{
		"a":         fmt2(a),
		"b":         fmt2(b),
		"d":         fmt2(d),
		"theta_deg": strconv.Itoa(thetaDeg),
	})
}

func genDeformationKP2(cid string, kp int) generator.Problem {
	// Jacobian determinant J = det F = a d - b c.
	aHund := limit(150, 300)
	dHund := limit(150, 300)
	bHund := limit(-50, 50)
	cHund := limit(-50, 50)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	c := float64(cHund) / 100.0
	d := float64(dHund) / 100.0
	j := a*d - b*c
	ans := fmt3(j)
	q := fmt.Sprintf("Uma deformação planar homogênea tem gradiente de deformação $F = [[%s, %s], [%s, %s]]$. Calcule seu determinante jacobiano, a razão de volume local J.", fmt2(a), fmt2(b), fmt2(c), fmt2(d))
	ex := fmt.Sprintf("O jacobiano é $J = \\det F = (%s)(%s) - (%s)(%s) = %s$, então a área local se expande por esse fator.", fmt2(a), fmt2(d), fmt2(b), fmt2(c), ans)
	return mkProblem(cid, "kin_deformation_jacobian", kp, q, ans, ex, meta("1", "dimensionless", "razão de área positiva", "referencial material cartesiano bidimensional", "deformação planar homogênea com det F positivo", "det F = 1 é movimento isocórico que preserva área"), map[string]string{
		"a": fmt2(a),
		"b": fmt2(b),
		"c": fmt2(c),
		"d": fmt2(d),
	})
}

func genDeformationKP3(cid string, kp int) generator.Problem {
	// Cauchy-Green right tensor C = F^T F, ask C_12 = a b + c d.
	aHund := limit(50, 300)
	bHund := limit(-100, 100)
	cHund := limit(-100, 100)
	dHund := limit(50, 300)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	c := float64(cHund) / 100.0
	d := float64(dHund) / 100.0
	c12 := a*b + c*d
	ans := fmt3(c12)
	q := fmt.Sprintf("Uma deformação planar tem gradiente de deformação $F = [[%s, %s], [%s, %s]]$. Calcule a componente fora da diagonal $C_{12}$ do tensor de alongamento à direita de Cauchy-Green $C = F^T F$.", fmt2(a), fmt2(b), fmt2(c), fmt2(d))
	ex := fmt.Sprintf("Multiplicando $F^T F$ obtém-se $C_{12} = (%s)(%s) + (%s)(%s) = %s$.", fmt2(a), fmt2(b), fmt2(c), fmt2(d), ans)
	return mkProblem(cid, "kin_deformation_cauchy_green", kp, q, ans, ex, meta("1", "dimensionless", "componente de tensor com sinal", "referencial material cartesiano bidimensional", "deformação homogênea finita", "rotação rígida dá C = I"), map[string]string{
		"a": fmt2(a),
		"b": fmt2(b),
		"c": fmt2(c),
		"d": fmt2(d),
	})
}

// 6. fluids.kin.strain_tensors

func genStrainKP1(cid string, kp int) generator.Problem {
	// Infinitesimal strain from linear displacement gradients.
	aHund := limit(-100, 100)
	bHund := limit(-100, 100)
	cHund := limit(-100, 100)
	dHund := limit(-100, 100)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	c := float64(cHund) / 100.0
	d := float64(dHund) / 100.0
	epsxy := (b + c) / 2.0
	ans := fmt3(epsxy)
	q := fmt.Sprintf("Um campo de deslocamentos pequenos tem gradientes $u_x = %s x + %s y$ e $u_y = %s x + %s y$. Calcule a componente de deformação infinitesimal $\\varepsilon_{xy}$.", fmt2(a), fmt2(b), fmt2(c), fmt2(d))
	ex := fmt.Sprintf("O tensor de deformação simétrico tem componente fora da diagonal $\\varepsilon_{xy} = (\\partial u_x/\\partial y + \\partial u_y/\\partial x)/2 = (%s + %s)/2 = %s$.", fmt2(b), fmt2(c), ans)
	return mkProblem(cid, "kin_strain_infinitesimal_shear", kp, q, ans, ex, meta("1", "dimensionless", "componente de deformação com sinal", "campo de deslocamento cartesiano bidimensional", "cinemática linearizada de pequenos gradientes", "b = -c dá cisalhamento simétrico nulo"), map[string]string{
		"a": fmt2(a),
		"b": fmt2(b),
		"c": fmt2(c),
		"d": fmt2(d),
	})
}

func genStrainKP2(cid string, kp int) generator.Problem {
	// Finite Green-Lagrange strain for x = (1+s) X + a X^2.
	sHund := limit(0, 50)
	aHund := limit(1, 50)
	xTenth := limit(5, 500)
	s := float64(sHund) / 100.0
	a := float64(aHund) / 100.0
	X := float64(xTenth) / 10.0
	F := 1.0 + s + 2.0*a*X
	E := (F*F - 1.0) / 2.0
	ans := fmt3(E)
	q := fmt.Sprintf("Uma deformação unidimensional é $x(X) = (1 + %s)X + %s X^2$ com X em m. Calcule a deformação de Green-Lagrange $E = (F^2 - 1)/2$ em X = %s m.", fmt2(s), fmt2(a), fmt2(X))
	ex := fmt.Sprintf("Aqui $F = dx/dX = 1 + %s + 2(%s)(%s) = %s$, então $E = (F^2 - 1)/2 = %s$.", fmt2(s), fmt2(a), fmt2(X), fmt3(F), ans)
	return mkProblem(cid, "kin_strain_green_lagrange", kp, q, ans, ex, meta("1", "dimensionless", "deformação extensional positiva", "coordenada material unidimensional X", "deformação finita com x(X) monotonicamente crescente", "a = 0 reduz à deformação de engenharia uniforme s"), map[string]string{
		"s":       fmt2(s),
		"a_inv_m": fmt2(a),
		"X_m":     fmt2(X),
	})
}

func genStrainKP3(cid string, kp int) generator.Problem {
	// Principal strain maximum for symmetric 2D strain [[a,c],[c,b]].
	aHund := limit(-100, 200)
	bHund := limit(-100, 200)
	cHund := limit(-100, 100)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	c := float64(cHund) / 100.0
	mean := (a + b) / 2.0
	rad := math.Hypot((a-b)/2.0, c)
	lmax := mean + rad
	ans := fmt3(lmax)
	q := fmt.Sprintf("Um estado de deformação plana tem tensor $\\varepsilon = [[%s, %s], [%s, %s]]$. Calcule sua maior deformação principal.", fmt2(a), fmt2(c), fmt2(c), fmt2(b))
	ex := fmt.Sprintf("Para um tensor bidimensional simétrico os autovalores são $(a+b)/2 \\pm \\sqrt{((a-b)/2)^2 + c^2}$, então a maior deformação principal é %s.", ans)
	return mkProblem(cid, "kin_strain_principal_max", kp, q, ans, ex, meta("1", "dimensionless", "maior deformação principal algébrica", "plano de deformação principal bidimensional", "tensor de deformações infinitesimais simétrico", "c = 0 fornece a maior entrada diagonal"), map[string]string{
		"a": fmt2(a),
		"b": fmt2(b),
		"c": fmt2(c),
	})
}

// 7. fluids.kin.rate_of_strain

func genRateStrainKP1(cid string, kp int) generator.Problem {
	// Rate-of-strain off-diagonal component D_xy = (b+c)/2.
	aHund := limit(-100, 100)
	bHund := limit(-100, 100)
	cHund := limit(-100, 100)
	dHund := limit(-100, 100)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	c := float64(cHund) / 100.0
	d := float64(dHund) / 100.0
	dxy := (b + c) / 2.0
	ans := fmt3(dxy)
	q := fmt.Sprintf("Um tensor gradiente de velocidade tem componentes $\\partial u_i/\\partial x_j$ dadas pela matriz $[[%s, %s], [%s, %s]]$ em 1/s. Calcule a componente da taxa de deformação $D_{xy}$.", fmt2(a), fmt2(b), fmt2(c), fmt2(d))
	ex := fmt.Sprintf("Por definição $D = (L + L^T)/2$, então $D_{xy} = (%s + %s)/2 = %s$ 1/s.", fmt2(b), fmt2(c), ans)
	return mkProblem(cid, "kin_rate_strain_component", kp, q, ans, ex, meta("s^-1", "T^-1", "taxa de cisalhamento com sinal", "gradiente de velocidade cartesiano bidimensional", "campo de velocidade suave incompressível ou compressível", "b = -c fornece taxa de cisalhamento pura nula"), map[string]string{
		"a": fmt2(a),
		"b": fmt2(b),
		"c": fmt2(c),
		"d": fmt2(d),
	})
}

func genRateStrainKP2(cid string, kp int) generator.Problem {
	// Spin tensor component Omega_xy = (b - c)/2.
	aHund := limit(-100, 100)
	bHund := limit(-100, 100)
	cHund := limit(-100, 100)
	dHund := limit(-100, 100)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	c := float64(cHund) / 100.0
	d := float64(dHund) / 100.0
	omega := (b - c) / 2.0
	ans := fmt3(omega)
	q := fmt.Sprintf("Um elemento de fluido tem matriz gradiente de velocidade $[[%s, %s], [%s, %s]]$ em 1/s. Calcule a componente do tensor de rotação $\\Omega_{xy}$ em 1/s.", fmt2(a), fmt2(b), fmt2(c), fmt2(d))
	ex := fmt.Sprintf("O tensor de rotação é a parte antissimétrica $\\Omega = (L - L^T)/2$, fornecendo $\\Omega_{xy} = (%s - %s)/2 = %s$ 1/s.", fmt2(b), fmt2(c), ans)
	return mkProblem(cid, "kin_spin_tensor_component", kp, q, ans, ex, meta("s^-1", "T^-1", "taxa de rotação com sinal", "gradiente de velocidade cartesiano bidimensional", "rotação de corpo rígido mais deformação irrotacional", "b = c fornece rotação nula"), map[string]string{
		"a": fmt2(a),
		"b": fmt2(b),
		"c": fmt2(c),
		"d": fmt2(d),
	})
}

func genRateStrainKP3(cid string, kp int) generator.Problem {
	// Magnitude of diagonal rate-of-strain tensor: sqrt(a^2+b^2+c^2).
	aHund := limit(10, 300)
	bHund := limit(10, 300)
	cHund := limit(10, 300)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	c := float64(cHund) / 100.0
	mag := math.Sqrt(a*a + b*b + c*c)
	ans := fmt3(mag)
	q := fmt.Sprintf("Um escoamento com deformação tridimensional tem tensor taxa de deformação diagonal $D = \\operatorname{diag}(%s, %s, %s)$ em 1/s. Calcule a norma de Frobenius $\\sqrt{D:D}$ em 1/s.", fmt2(a), fmt2(b), fmt2(c))
	ex := fmt.Sprintf("Para um tensor diagonal $D:D = a^2 + b^2 + c^2$, então a norma é $\\sqrt{%s^2 + %s^2 + %s^2} = %s$ 1/s.", fmt2(a), fmt2(b), fmt2(c), ans)
	return mkProblem(cid, "kin_rate_strain_norm", kp, q, ans, ex, meta("s^-1", "T^-1", "magnitude positiva da taxa de deformação", "eixos principais de deformação tridimensionais", "tensor taxa de deformação simétrico", "componentes nulas reduzem à taxa uniaxial restante"), map[string]string{
		"a": fmt2(a),
		"b": fmt2(b),
		"c": fmt2(c),
	})
}

// 8. fluids.kin.vorticity

func genVorticityKP1(cid string, kp int) generator.Problem {
	// Vorticity z-component for linear field u=(a x + b y, c x + d y): c - b.
	aHund := limit(-100, 100)
	bHund := limit(-100, 100)
	cHund := limit(-100, 100)
	dHund := limit(-100, 100)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	c := float64(cHund) / 100.0
	d := float64(dHund) / 100.0
	vort := c - b
	ans := fmt3(vort)
	q := fmt.Sprintf("Um campo de velocidade plano tem $u = %s x + %s y$ e $v = %s x + %s y$ em m/s. Calcule a componente z da vorticidade em 1/s.", fmt2(a), fmt2(b), fmt2(c), fmt2(d))
	ex := fmt.Sprintf("A vorticidade é $\\omega_z = \\partial v/\\partial x - \\partial u/\\partial y = %s - %s = %s$ 1/s.", fmt2(c), fmt2(b), ans)
	return mkProblem(cid, "kin_vorticity_planar_linear", kp, q, ans, ex, meta("s^-1", "T^-1", "vorticidade anti-horária com sinal", "coordenadas cartesianas bidimensionais", "gradiente de velocidade plano suave", "c = b fornece escoamento irrotacional"), map[string]string{
		"a": fmt2(a),
		"b": fmt2(b),
		"c": fmt2(c),
		"d": fmt2(d),
	})
}

func genVorticityKP2(cid string, kp int) generator.Problem {
	// Polar swirl v_theta = a r^n + b r^m: omega_z = a(n+1) r^(n-1) + b(m+1) r^(m-1).
	n := limit(0, 3)
	m := limit(0, 3)
	if m == n {
		m = (m + 1) % 4
	}
	aHund := limit(1, 100)
	bHund := limit(1, 100)
	rTenth := limit(5, 100)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	r := float64(rTenth) / 10.0
	term1 := a * float64(n+1) * math.Pow(r, float64(n-1))
	term2 := b * float64(m+1) * math.Pow(r, float64(m-1))
	vort := term1 + term2
	ans := fmt3(vort)
	q := fmt.Sprintf("Um vórtice axialmente simétrico plano tem velocidade tangencial $v_\\theta = %s r^{%d} + %s r^{%d}$ com r em m e v em m/s. Calcule a magnitude da vorticidade em r = %s m em 1/s.", fmt2(a), n, fmt2(b), m, fmt2(r))
	ex := fmt.Sprintf("Em coordenadas polares $\\omega_z = (1/r)\\,d(r v_\\theta)/dr$, então cada potência contribui com $(k+1)a_k r^{k-1}$ e o valor aqui é %s 1/s.", ans)
	return mkProblem(cid, "kin_vorticity_polar_power", kp, q, ans, ex, meta("s^-1", "T^-1", "vorticidade axial com sinal", "coordenadas polares r e teta", "vórtice axialmente simétrico suave longe de r = 0", "n = -1 fornece vórtice potencial com vorticidade nula"), map[string]string{
		"a":   fmt2(a),
		"b":   fmt2(b),
		"n":   strconv.Itoa(n),
		"m":   strconv.Itoa(m),
		"r_m": fmt2(r),
	})
}

func genVorticityKP3(cid string, kp int) generator.Problem {
	// Vorticity magnitude for u = (a y, b z, c x): (-b, -c, -a).
	aHund := limit(10, 200)
	bHund := limit(10, 200)
	cHund := limit(10, 200)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	c := float64(cHund) / 100.0
	mag := math.Sqrt(a*a + b*b + c*c)
	ans := fmt3(mag)
	q := fmt.Sprintf("Um campo de velocidade tridimensional tem $u = %s y$, $v = %s z$ e $w = %s x$ em m/s. Calcule a magnitude do seu vetor vorticidade em 1/s.", fmt2(a), fmt2(b), fmt2(c))
	ex := fmt.Sprintf("O rotacional é $(-b, -c, -a)$, então a magnitude da vorticidade é $\\sqrt{a^2 + b^2 + c^2} = %s$ 1/s.", ans)
	return mkProblem(cid, "kin_vorticity_3d_field", kp, q, ans, ex, meta("s^-1", "T^-1", "magnitude positiva da vorticidade", "coordenadas cartesianas tridimensionais", "campo de velocidade tridimensional linear suave", "todas as constantes nulas dão repouso irrotacional"), map[string]string{
		"a": fmt2(a),
		"b": fmt2(b),
		"c": fmt2(c),
	})
}

// 9. fluids.kin.circulation

func genCirculationKP1(cid string, kp int) generator.Problem {
	// v_theta = a r + b/r: circulation around circle radius r is 2 pi (a r^2 + b).
	aHund := limit(1, 100)
	bHund := limit(1, 500)
	rTenth := limit(5, 100)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	r := float64(rTenth) / 10.0
	gamma := 2.0 * math.Pi * (a*r*r + b)
	ans := fmt2(gamma)
	q := fmt.Sprintf("Um escoamento plano tem velocidade tangencial $v_\\theta = %s r + %s/r$ com r em m e v em m/s. Calcule a circulação ao redor do círculo r = %s m em m²/s.", fmt2(a), fmt2(b), fmt2(r))
	ex := fmt.Sprintf("A circulação é $\\Gamma = \\oint v_\\theta\\,ds = 2\\pi r v_\\theta = 2\\pi(a r^2 + b) = %s$ m²/s.", ans)
	return mkProblem(cid, "kin_circulation_polar_circle", kp, q, ans, ex, meta("m² s^-1", "L² T^-1", "circulação positiva no sentido anti-horário", "círculo polar centrado na origem", "velocidade unívoca ao redor de um laço circular", "b = 0 dá circulação de rotação de corpo rígido"), map[string]string{
		"a_inv_s": fmt2(a),
		"b_m2_s":  fmt2(b),
		"r_m":     fmt2(r),
	})
}

func genCirculationKP2(cid string, kp int) generator.Problem {
	// Disk vorticity omega_z = a + b r^2: Gamma = pi a R^2 + (pi/2) b R^4.
	aHund := limit(1, 100)
	bHund := limit(1, 100)
	rTenth := limit(5, 100)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	R := float64(rTenth) / 10.0
	gamma := math.Pi*a*R*R + 0.5*math.Pi*b*math.Pow(R, 4)
	ans := fmt2(gamma)
	q := fmt.Sprintf("Um escoamento plano tem vorticidade $\\omega_z = %s + %s r^2$ em 1/s com r em m. Use o teorema de Stokes para calcular a circulação em m²/s ao redor do círculo r = %s m.", fmt2(a), fmt2(b), fmt2(R))
	ex := fmt.Sprintf("Integrando a vorticidade sobre o disco obtém-se $\\Gamma = \\int_0^R (a + b r^2)2\\pi r\\,dr = \\pi a R^2 + (\\pi/2) b R^4 = %s$ m²/s.", ans)
	return mkProblem(cid, "kin_circulation_stokes_disk", kp, q, ans, ex, meta("m² s^-1", "L² T^-1", "circulação positiva no sentido anti-horário", "disco polar centrado na origem", "campo de vorticidade suave dentro do laço", "b = 0 dá vorticidade uniforme pi a R²"), map[string]string{
		"a_inv_s":   fmt2(a),
		"b_inv_sm2": fmt2(b),
		"R_m":       fmt2(R),
	})
}

func genCirculationKP3(cid string, kp int) generator.Problem {
	// Linear shear u = a y, v = b x around rectangle W x H: Gamma = (b - a) W H.
	aHund := limit(-100, 100)
	bHund := limit(-100, 100)
	wTenth := limit(1, 100)
	hTenth := limit(1, 100)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	w := float64(wTenth) / 10.0
	h := float64(hTenth) / 10.0
	gamma := (b - a) * w * h
	ans := fmt3(gamma)
	q := fmt.Sprintf("Um campo de velocidade plano tem $u = %s y$ e $v = %s x$ em m/s. Calcule a circulação em m²/s ao redor de um retângulo de largura %s m e altura %s m alinhado com os eixos.", fmt2(a), fmt2(b), fmt2(w), fmt2(h))
	ex := fmt.Sprintf("A vorticidade é $\\omega_z = b - a = %s$ 1/s, então o teorema de Stokes dá $\\Gamma = \\omega_z W H = %s$ m²/s.", fmt3(b-a), ans)
	return mkProblem(cid, "kin_circulation_rectangle_shear", kp, q, ans, ex, meta("m² s^-1", "L² T^-1", "circulação positiva no sentido anti-horário", "laço retangular alinhado com os eixos", "campo de cisalhamento plano linear", "b = a dá deformação irrotacional e circulação nula"), map[string]string{
		"a_inv_s": fmt2(a),
		"b_inv_s": fmt2(b),
		"W_m":     fmt2(w),
		"H_m":     fmt2(h),
	})
}

// 10. fluids.kin.stream_function

func genStreamFunctionKP1(cid string, kp int) generator.Problem {
	// psi = a x y + b y^2: u = dpsi/dy = a x + 2 b y.
	aHund := limit(-100, 100)
	bHund := limit(-100, 100)
	xTenth := limit(5, 100)
	yTenth := limit(5, 100)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	x := float64(xTenth) / 10.0
	y := float64(yTenth) / 10.0
	u := a*x + 2.0*b*y
	ans := fmt3(u)
	q := fmt.Sprintf("Um escoamento plano incompressível tem função corrente $\\psi = %s x y + %s y^2$ com x e y em m e psi em m²/s. Calcule a componente horizontal da velocidade u em x = %s m e y = %s m.", fmt2(a), fmt2(b), fmt2(x), fmt2(y))
	ex := fmt.Sprintf("Por definição $u = \\partial\\psi/\\partial y = a x + 2 b y = %s x + 2(%s)y$, que no ponto indicado dá %s m/s.", fmt2(a), fmt2(b), ans)
	return mkProblem(cid, "kin_stream_function_velocity", kp, q, ans, ex, meta("m/s", "L T^-1", "componente horizontal da velocidade com sinal", "coordenadas cartesianas bidimensionais", "escoamento plano incompressível com psi suave", "b = 0 dá u = a x independente de y"), map[string]string{
		"a":   fmt2(a),
		"b":   fmt2(b),
		"x_m": fmt2(x),
		"y_m": fmt2(y),
	})
}

func genStreamFunctionKP2(cid string, kp int) generator.Problem {
	// psi = a y + b y^2, flow per unit depth between y1 and y2: |psi(y2)-psi(y1)|.
	a := limit(1, 100)
	bHund := limit(-50, 50)
	y1Tenth := limit(1, 60)
	y2Tenth := limit(2, 100)
	if y2Tenth <= y1Tenth {
		y2Tenth = y1Tenth + limit(1, 40)
	}
	aF := float64(a)
	b := float64(bHund) / 100.0
	y1 := float64(y1Tenth) / 10.0
	y2 := float64(y2Tenth) / 10.0
	qflow := math.Abs(aF*(y2-y1) + b*(y2*y2-y1*y1))
	ans := fmt2(qflow)
	q := fmt.Sprintf("Um escoamento plano incompressível tem função corrente $\\psi = %d y + %s y^2$ em m²/s com y em m. Calcule a vazão volumétrica por unidade de profundidade em m²/s entre as linhas de corrente y = %s m e y = %s m.", a, fmt2(b), fmt2(y1), fmt2(y2))
	ex := fmt.Sprintf("Para uma função corrente a vazão por profundidade é $|\\psi(y_2) - \\psi(y_1)|$, que resulta em %s m²/s.", ans)
	return mkProblem(cid, "kin_stream_function_flow_rate", kp, q, ans, ex, meta("m² s^-1", "L² T^-1", "magnitude positiva da vazão", "plano cartesiano bidimensional de função corrente", "escoamento plano incompressível", "y2 -> y1 dá vazão nula"), map[string]string{
		"a":       strconv.Itoa(a),
		"b_inv_s": fmt2(b),
		"y1_m":    fmt2(y1),
		"y2_m":    fmt2(y2),
	})
}

func genStreamFunctionKP3(cid string, kp int) generator.Problem {
	// Uniform stream plus source in polar: psi = U r sin(theta) + (m/(2 pi)) theta; v_r = U cos(theta) + m/(2 pi r).
	u := limit(1, 50)
	m := limit(1, 500)
	rTenth := limit(5, 200)
	thetaDeg := limit(5, 355)
	for thetaDeg == 0 {
		thetaDeg = limit(5, 355)
	}
	U := float64(u)
	mf := float64(m)
	r := float64(rTenth) / 10.0
	th := float64(thetaDeg) * math.Pi / 180.0
	vr := U*math.Cos(th) + mf/(2*math.Pi*r)
	ans := fmt2(vr)
	q := fmt.Sprintf("Uma função corrente polar é $\\psi = %d r\\sin\\theta + (%d/(2\\pi))\\theta$ com r em m e psi em m²/s. Calcule a componente radial da velocidade em m/s em r = %s m e theta = %d graus.", u, m, fmt2(r), thetaDeg)
	ex := fmt.Sprintf("A velocidade radial é $v_r = (1/r)\\partial\\psi/\\partial\\theta = U\\cos\\theta + m/(2\\pi r)$, que resulta em %s m/s.", ans)
	return mkProblem(cid, "kin_stream_function_polar_source", kp, q, ans, ex, meta("m/s", "L T^-1", "positivo radialmente para fora", "coordenadas polares r e teta", "superposição de escoamento uniforme e fonte pontual", "r -> infinito faz a velocidade radial tender a U cos theta"), map[string]string{
		"U_ms":      strconv.Itoa(u),
		"m_m2_s":    strconv.Itoa(m),
		"r_m":       fmt2(r),
		"theta_deg": strconv.Itoa(thetaDeg),
	})
}
