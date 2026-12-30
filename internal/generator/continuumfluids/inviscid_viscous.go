package continuumfluids

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 31. fluids.iv.euler_equations

func genEulerKP1(cid string, kp int) generator.Problem {
	// Horizontal inviscid acceleration from pressure difference: a = (p1-p2)/(rho L).
	p1 := limit(100, 500)
	p2 := limit(50, 450)
	rho := limit(700, 1300)
	lTenth := limit(1, 500)
	L := float64(lTenth) / 10.0
	a := float64(p1-p2) * 1000.0 / (float64(rho) * L)
	ans := fmt2(a)
	q := fmt.Sprintf("Um líquido invíscido de densidade %d kg/m³ acelera horizontalmente de pressão %d kPa para %d kPa ao longo de um comprimento de %s m. Usando a equação de Euler, calcule a aceleração em m/s².", rho, p1, p2, fmt2(L))
	ex := fmt.Sprintf("A equação de Euler unidimensional fornece $a = (p_1 - p_2)/(\\rho L) = %s$ m/s².", ans)
	return mkProblem(cid, "iv_euler_pressure_accel", kp, q, ans, ex, meta("m s^-2", "L T^-2", "positiva ao longo da queda de pressão", "linha de corrente horizontal unidimensional", "escoamento estacionário invíscido com densidade uniforme", "p1 = p2 resulta em aceleração nula"), map[string]string{
		"p1_kPa":   strconv.Itoa(p1),
		"p2_kPa":   strconv.Itoa(p2),
		"rho_kgm3": strconv.Itoa(rho),
		"L_m":      fmt2(L),
	})
}

func genEulerKP2(cid string, kp int) generator.Problem {
	// Vertical Euler balance: a_z = -(1/rho) dp/dz - g.
	rho := limit(700, 1300)
	dpdz := limit(-50000, 50000)
	a := -float64(dpdz)/float64(rho) - gravity
	ans := fmt2(a)
	q := fmt.Sprintf("Um fluido de densidade %d kg/m³ tem um gradiente de pressão vertical $dp/dz = %d$ Pa/m, em que z aponta para cima. Usando a equação de Euler com $g = 9.81$ m/s², calcule a aceleração vertical em m/s².", rho, dpdz)
	ex := fmt.Sprintf("Para movimento vertical invíscido $a_z = -(1/\\rho)dp/dz - g = %s$ m/s².", ans)
	return mkProblem(cid, "iv_euler_vertical_gravity", kp, q, ans, ex, meta("m s^-2", "L T^-2", "positivo para cima", "coordenada vertical z", "escoamento estacionário invíscido com densidade constante", "hidrostática dp/dz = -rho g resulta em aceleração nula"), map[string]string{
		"rho_kgm3": strconv.Itoa(rho),
		"dpdz_Pam": strconv.Itoa(dpdz),
	})
}

func genEulerKP3(cid string, kp int) generator.Problem {
	// Normal pressure gradient across curved streamline: dp/dn = rho v^2/R.
	rho := limit(700, 1300)
	vTenth := limit(1, 500)
	rTenth := limit(1, 500)
	v := float64(vTenth) / 10.0
	R := float64(rTenth) / 10.0
	dpdn := float64(rho) * v * v / R
	ans := fmt2(dpdn)
	q := fmt.Sprintf("Um escoamento estacionário invíscido de densidade %d kg/m³ segue uma linha de corrente curva de raio %s m com velocidade %s m/s. Calcule o módulo do gradiente de pressão normal $|\\partial p/\\partial n|$ em Pa/m a partir da equação de Euler em coordenadas de linha de corrente.", rho, fmt2(R), fmt2(v))
	ex := fmt.Sprintf("O equilíbrio da aceleração centrípeta fornece $|\\partial p/\\partial n| = \\rho v^2/R = %s$ Pa/m.", ans)
	return mkProblem(cid, "iv_euler_curved_pressure", kp, q, ans, ex, meta("Pa/m", "M L^-2 T^-2", "a pressão positiva aumenta em direção ao centro de curvatura", "coordenadas de linha de corrente com normal n", "escoamento estacionário invíscido ao longo de uma linha de corrente circular", "R -> infinito resulta em gradiente normal nulo"), map[string]string{
		"rho_kgm3": strconv.Itoa(rho),
		"v_ms":     fmt2(v),
		"R_m":      fmt2(R),
	})
}

// 32. fluids.iv.bernoulli

func genBernoulliKP1(cid string, kp int) generator.Problem {
	// Bernoulli between two stations: p2 = p1 + 0.5 rho (v1^2 - v2^2) - rho g dz.
	p1 := limit(200, 500)
	v1Tenth := limit(10, 150)
	v2Tenth := limit(10, 200)
	dzTenth := limit(-50, 50)
	rho := limit(700, 1200)
	v1 := float64(v1Tenth) / 10.0
	v2 := float64(v2Tenth) / 10.0
	dz := float64(dzTenth) / 10.0
	p2 := float64(p1) + (0.5*float64(rho)*(v1*v1-v2*v2)-float64(rho)*gravity*dz)/1000.0
	ans := fmt2(p2)
	q := fmt.Sprintf("Água com densidade %d kg/m³ escoa ao longo de uma linha de corrente da estação 1 a %d kPa e %s m/s até a estação 2 a %s m/s e elevação %s m mais alta. Usando a equação de Bernoulli com $g = 9.81$ m/s², calcule a pressão na estação 2 em kPa.", rho, p1, fmt2(v1), fmt2(v2), fmt2(dz))
	ex := fmt.Sprintf("A equação de Bernoulli fornece $p_2 = p_1 + \\frac{1}{2}\\rho(v_1^2 - v_2^2) - \\rho g \\Delta z = %s$ kPa.", ans)
	return mkProblem(cid, "iv_bernoulli_pressure", kp, q, ans, ex, meta("kPa", "M L^-1 T^-2", "pressão absoluta positiva", "coordenada ao longo da linha de corrente com elevação z", "escoamento estacionário, incompressível e não viscoso ao longo de uma linha de corrente", "v1 = v2 e dz = 0 dão p2 = p1"), map[string]string{
		"p1_kPa":   strconv.Itoa(p1),
		"v1_ms":    fmt2(v1),
		"v2_ms":    fmt2(v2),
		"dz_m":     fmt2(dz),
		"rho_kgm3": strconv.Itoa(rho),
	})
}

func genBernoulliKP2(cid string, kp int) generator.Problem {
	// Torricelli efflux with discharge coefficient: Q = Cd A sqrt(2 g h).
	dCm := limit(2, 50)
	hTenth := limit(5, 500)
	cdHund := limit(60, 98)
	d := float64(dCm) / 100.0
	h := float64(hTenth) / 10.0
	cd := float64(cdHund) / 100.0
	area := math.Pi * d * d / 4.0
	Q := cd * area * math.Sqrt(2.0*gravity*h) * 1000.0
	ans := fmt2(Q)
	q := fmt.Sprintf("Um tanque com profundidade de líquido %s m descarrega através de um orifício circular de diâmetro %d cm com coeficiente de descarga %s. Usando a lei de Torricelli e $g = 9.81$ m/s², calcule a vazão em L/s.", fmt2(h), dCm, fmt2(cd))
	ex := fmt.Sprintf("A velocidade de efusão é $\\sqrt{2gh}$ e $Q = C_d A\\sqrt{2gh} = %s$ L/s.", ans)
	return mkProblem(cid, "iv_bernoulli_torricelli_efflux", kp, q, ans, ex, meta("L/s", "L³ T^-1", "vazão de saída positiva", "tanque vertical com orifício no fundo", "efusão quase estacionária e não viscosa corrigida pelo coeficiente de descarga", "h -> 0 dá vazão nula"), map[string]string{
		"d_cm": strconv.Itoa(dCm),
		"h_m":  fmt2(h),
		"Cd":   fmt2(cd),
	})
}

func genBernoulliKP3(cid string, kp int) generator.Problem {
	// Venturi meter flow rate: Q = A2 sqrt(2 dp/(rho(1 - (A2/A1)^2))).
	d1Mm := limit(50, 300)
	d2Mm := limit(10, d1Mm-1)
	dpKPa := limit(1, 200)
	rho := limit(700, 1300)
	d1 := float64(d1Mm) / 1000.0
	d2 := float64(d2Mm) / 1000.0
	A2 := math.Pi * d2 * d2 / 4.0
	beta := (d2 * d2) / (d1 * d1)
	Q := A2 * math.Sqrt(2.0*float64(dpKPa)*1000.0/(float64(rho)*(1.0-beta*beta))) * 1000.0
	ans := fmt2(Q)
	q := fmt.Sprintf("Um medidor de Venturi com diâmetro de entrada %d mm e diâmetro da garganta %d mm transporta líquido de densidade %d kg/m³. A queda de pressão entre a entrada e a garganta é %d kPa. Calcule a vazão volumétrica ideal em L/s.", d1Mm, d2Mm, rho, dpKPa)
	ex := fmt.Sprintf("Bernoulli mais continuidade fornecem $Q = A_2\\sqrt{2\\Delta p/[\\rho(1-(A_2/A_1)^2)]} = %s$ L/s.", ans)
	return mkProblem(cid, "iv_bernoulli_venturi_flow", kp, q, ans, ex, meta("L/s", "L³ T^-1", "fluxo positivo da entrada para a garganta", "tubo de Venturi axissimétrico", "escoamento estacionário, incompressível e não viscoso com perfis uniformes", "delta p = 0 dá vazão nula"), map[string]string{
		"d1_mm":    strconv.Itoa(d1Mm),
		"d2_mm":    strconv.Itoa(d2Mm),
		"dp_kPa":   strconv.Itoa(dpKPa),
		"rho_kgm3": strconv.Itoa(rho),
	})
}

// 33. fluids.iv.kelvin_circulation

func genKelvinKP1(cid string, kp int) generator.Problem {
	// Kelvin circulation conservation: omega2 = omega1 A1 / A2.
	omega1Hund := limit(100, 50000)
	a1 := limit(5, 500)
	a2 := limit(5, 500)
	omega1 := float64(omega1Hund) / 100.0
	omega2 := omega1 * float64(a1) / float64(a2)
	ans := fmt2(omega2)
	q := fmt.Sprintf("Um contorno material em escoamento barotrópico não viscoso encerra uma área de %d cm² com vorticidade uniforme %s 1/s. Sob deformação incompressível, a área do contorno torna-se %d cm². Pelo teorema de Kelvin, calcule a nova vorticidade em 1/s.", a1, fmt2(omega1), a2)
	ex := fmt.Sprintf("O teorema de Kelvin mantém $\\Gamma = \\omega A$ constante, então $\\omega_2 = \\omega_1 A_1/A_2 = %s$ 1/s.", ans)
	return mkProblem(cid, "iv_kelvin_circulation_area", kp, q, ans, ex, meta("s^-1", "T^-1", "vorticidade com sinal", "contorno material em escoamento bidimensional", "escoamento barotrópico não viscoso com forças de corpo conservativas", "A2 = A1 preserva a vorticidade"), map[string]string{
		"omega1_invs": fmt2(omega1),
		"A1_cm2":      strconv.Itoa(a1),
		"A2_cm2":      strconv.Itoa(a2),
	})
}

func genKelvinKP2(cid string, kp int) generator.Problem {
	// Helmholtz vortex stretching: omega2 = omega1 L2/L1.
	omega1Hund := limit(100, 50000)
	l1 := limit(5, 500)
	l2 := limit(5, 500)
	omega1 := float64(omega1Hund) / 100.0
	omega2 := omega1 * float64(l2) / float64(l1)
	ans := fmt2(omega2)
	q := fmt.Sprintf("Um tubo de vórtice incompressível tem vorticidade %s 1/s quando seu comprimento é %d cm. Ele é esticado até um comprimento de %d cm ao longo de seu eixo. Usando o estiramento de vórtice de Helmholtz, calcule a nova vorticidade axial em 1/s.", fmt2(omega1), l1, l2)
	ex := fmt.Sprintf("Os teoremas de Helmholtz com incompressibilidade fornecem $\\omega_2 = \\omega_1 L_2/L_1 = %s$ 1/s.", ans)
	return mkProblem(cid, "iv_kelvin_helmholtz_stretching", kp, q, ans, ex, meta("s^-1", "T^-1", "vorticidade axial com sinal", "eixo do tubo de vórtice material", "escoamento incompressível e não viscoso com linhas de vórtice congeladas", "L2 = L1 preserva a vorticidade"), map[string]string{
		"omega1_invs": fmt2(omega1),
		"L1_cm":       strconv.Itoa(l1),
		"L2_cm":       strconv.Itoa(l2),
	})
}

func genKelvinKP3(cid string, kp int) generator.Problem {
	// Baroclinic circulation generation magnitude: A |grad rho x grad p|/rho^2.
	gradRho := limit(1, 100)
	gradPHund := limit(100, 100000)
	thetaDeg := limit(5, 85)
	rho := limit(700, 1300)
	aHund := limit(1, 500)
	gradP := float64(gradPHund) / 100.0
	A := float64(aHund) / 100.0
	th := float64(thetaDeg) * math.Pi / 180.0
	gen := A * float64(gradRho) * gradP * math.Sin(th) / (float64(rho) * float64(rho))
	ans := fmt2(gen)
	q := fmt.Sprintf("Um contorno material de área %s m² está em um fluido de densidade %d kg/m³. O módulo do gradiente de densidade é %d kg/m⁴ e o módulo do gradiente de pressão é %s Pa/m, com ângulo de %d graus entre eles. Calcule o módulo da taxa de geração de circulação baroclínica em m²/s².", fmt2(A), rho, gradRho, fmt2(gradP), thetaDeg)
	ex := fmt.Sprintf("O teorema de Kelvin gera circulação através de $d\\Gamma/dt = A|\\nabla\\rho\\times\\nabla p|/\\rho^2 = %s$ m²/s².", ans)
	return mkProblem(cid, "iv_kelvin_baroclinic_source", kp, q, ans, ex, meta("m²/s²", "L² T^-2", "módulo de geração positivo", "contorno material com vetores gradiente", "escoamento não viscoso com gradientes de densidade e pressão desalinhados", "gradientes paralelos dão fonte baroclínica nula"), map[string]string{
		"grad_rho":   strconv.Itoa(gradRho),
		"grad_p_Pam": fmt2(gradP),
		"theta_deg":  strconv.Itoa(thetaDeg),
		"rho_kgm3":   strconv.Itoa(rho),
		"area_m2":    fmt2(A),
	})
}

// 34. fluids.iv.potential_flow

func genPotentialKP1(cid string, kp int) generator.Problem {
	// Potential phi = A(x^2-y^2)+Bxy: u = 2 A x + B y.
	aHund := limit(-100, 100)
	bHund := limit(-100, 100)
	xTenth := limit(1, 100)
	yTenth := limit(1, 100)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	x := float64(xTenth) / 10.0
	y := float64(yTenth) / 10.0
	u := 2.0*a*x + b*y
	ans := fmt3(u)
	q := fmt.Sprintf("Um escoamento plano incompressível e irrotacional tem potencial de velocidades $\\phi = %s(x^2 - y^2) + %s x y$ com x e y em m e phi em m²/s. Calcule a componente horizontal da velocidade u em x = %s m e y = %s m.", fmt2(a), fmt2(b), fmt2(x), fmt2(y))
	ex := fmt.Sprintf("Para um escoamento potencial $u = \\partial\\phi/\\partial x = 2A x + B y = 2(%s)(%s) + (%s)(%s) = %s$ m/s.", fmt2(a), fmt2(x), fmt2(b), fmt2(y), ans)
	return mkProblem(cid, "iv_potential_laplace_velocity", kp, q, ans, ex, meta("m/s", "L T^-1", "componente horizontal da velocidade com sinal", "plano potencial cartesiano bidimensional", "escoamento incompressível e irrotacional que satisfaz a equação de Laplace", "A = B = 0 resulta em velocidade nula"), map[string]string{
		"A":   fmt2(a),
		"B":   fmt2(b),
		"x_m": fmt2(x),
		"y_m": fmt2(y),
	})
}

func genPotentialKP2(cid string, kp int) generator.Problem {
	// Uniform stream plus source: u = U + m/(2 pi) x/(x^2+y^2).
	u := limit(1, 50)
	m := limit(1, 500)
	xTenth := limit(-100, 100)
	yTenth := limit(-100, 100)
	if xTenth == 0 && yTenth == 0 {
		xTenth = 10
	}
	x := float64(xTenth) / 10.0
	y := float64(yTenth) / 10.0
	r2 := x*x + y*y
	ux := float64(u) + float64(m)/(2.0*math.Pi)*x/r2
	ans := fmt2(ux)
	q := fmt.Sprintf("Um escoamento potencial superpõe uma corrente uniforme de %d m/s ao longo de x com uma fonte pontual de intensidade %d m²/s na origem. Calcule a componente horizontal da velocidade em x = %s m e y = %s m em m/s.", u, m, fmt2(x), fmt2(y))
	ex := fmt.Sprintf("A fonte adiciona velocidade $m x/(2\\pi r^2)$, então $u = U + m x/(2\\pi r^2) = %s$ m/s.", ans)
	return mkProblem(cid, "iv_potential_source_superposition", kp, q, ans, ex, meta("m/s", "L T^-1", "componente horizontal da velocidade com sinal", "plano potencial cartesiano bidimensional excluindo a origem da fonte", "superposição de escoamento uniforme e fonte irrotacional", "r -> infinito recupera u -> U"), map[string]string{
		"U_ms":  strconv.Itoa(u),
		"m_m2s": strconv.Itoa(m),
		"x_m":   fmt2(x),
		"y_m":   fmt2(y),
	})
}

func genPotentialKP3(cid string, kp int) generator.Problem {
	// Flow past cylinder at radius r > R: speed from radial and tangential components.
	u := limit(1, 50)
	rCm := limit(1, 50)
	rrCm := rCm + limit(1, 200)
	thetaDeg := limit(0, 85)
	U := float64(u)
	R := float64(rCm) / 100.0
	r := float64(rrCm) / 100.0
	th := float64(thetaDeg) * math.Pi / 180.0
	ratio := (R * R) / (r * r)
	vr := U * (1.0 - ratio) * math.Cos(th)
	vt := -U * (1.0 + ratio) * math.Sin(th)
	speed := math.Hypot(vr, vt)
	ans := fmt2(speed)
	q := fmt.Sprintf("Um escoamento potencial de velocidade uniforme %d m/s passa por um cilindro de raio %d cm. Calcule a velocidade do escoamento em m/s no raio %d cm e ângulo polar %d graus.", u, rCm, rrCm, thetaDeg)
	ex := fmt.Sprintf("As componentes radial e tangencial são $v_r = U(1-R^2/r^2)\\cos\\theta$ e $v_\\theta = -U(1+R^2/r^2)\\sin\\theta$, resultando em velocidade %s m/s.", ans)
	return mkProblem(cid, "iv_potential_cylinder_speed", kp, q, ans, ex, meta("m/s", "L T^-1", "módulo da velocidade positivo", "coordenadas polares fora do cilindro", "escoamento incompressível e irrotacional em torno de um cilindro circular", "r -> infinito resulta em velocidade U"), map[string]string{
		"U_ms":      strconv.Itoa(u),
		"R_cm":      strconv.Itoa(rCm),
		"r_cm":      strconv.Itoa(rrCm),
		"theta_deg": strconv.Itoa(thetaDeg),
	})
}

// 35. fluids.iv.complex_potential

func genComplexPotentialKP1(cid string, kp int) generator.Problem {
	// W = U z + (m/(2 pi)) ln z: speed at z = x + i y.
	u := limit(1, 50)
	m := limit(1, 500)
	xTenth := limit(-100, 100)
	yTenth := limit(-100, 100)
	if xTenth == 0 && yTenth == 0 {
		xTenth = 10
	}
	x := float64(xTenth) / 10.0
	y := float64(yTenth) / 10.0
	r2 := x*x + y*y
	ux := float64(u) + float64(m)/(2.0*math.Pi)*x/r2
	uy := float64(m) / (2.0 * math.Pi) * y / r2
	speed := math.Hypot(ux, uy)
	ans := fmt2(speed)
	q := fmt.Sprintf("Um potencial complexo é $W(z) = %d z + (%d/(2\\pi))\\ln z$ com z em m e W em m²/s. Calcule a velocidade do escoamento em m/s em z = %s + i(%s) m.", u, m, fmt2(x), fmt2(y))
	ex := fmt.Sprintf("A velocidade complexa é $dW/dz = U + m/(2\\pi z)$; tomando seu módulo no ponto indicado obtém-se %s m/s.", ans)
	return mkProblem(cid, "iv_complex_uniform_source_speed", kp, q, ans, ex, meta("m/s", "L T^-1", "módulo da velocidade positivo", "plano complexo excluindo o ponto de ramificação do logaritmo", "potencial complexo analítico para escoamento uniforme mais fonte", "r -> infinito resulta em velocidade U"), map[string]string{
		"U_ms":  strconv.Itoa(u),
		"m_m2s": strconv.Itoa(m),
		"x_m":   fmt2(x),
		"y_m":   fmt2(y),
	})
}

func genComplexPotentialKP2(cid string, kp int) generator.Problem {
	// W = A z^2 + B z: u - i v = 2 A z + B.
	aHund := limit(-100, 100)
	if aHund == 0 {
		aHund = 25
	}
	bHund := limit(-100, 100)
	xTenth := limit(-100, 100)
	yTenth := limit(-100, 100)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	x := float64(xTenth) / 10.0
	y := float64(yTenth) / 10.0
	ux := 2.0*a*x + b
	uy := -2.0 * a * y
	speed := math.Hypot(ux, uy)
	ans := fmt2(speed)
	q := fmt.Sprintf("Um potencial complexo é $W(z) = %s z^2 + %s z$ com z em m e W em m²/s. Calcule a velocidade do escoamento em m/s em z = %s + i(%s) m.", fmt2(a), fmt2(b), fmt2(x), fmt2(y))
	ex := fmt.Sprintf("A diferenciação fornece a velocidade complexa $2Az + B$, então $u = 2Ax + B$ e $v = -2Ay$; a velocidade é %s m/s.", ans)
	return mkProblem(cid, "iv_complex_quadratic_speed", kp, q, ans, ex, meta("m/s", "L T^-1", "módulo da velocidade positivo", "plano complexo com z cartesiano", "potencial complexo polinomial analítico", "A = 0 resulta em velocidade uniforme |B|"), map[string]string{
		"A":   fmt2(a),
		"B":   fmt2(b),
		"x_m": fmt2(x),
		"y_m": fmt2(y),
	})
}

func genComplexPotentialKP3(cid string, kp int) generator.Problem {
	// Joukowski mapping z = zeta + a^2/zeta of circle |zeta| = R: y = (R - a^2/R) sin theta.
	rCm := limit(5, 100)
	aCm := limit(1, 80)
	thetaDeg := limit(0, 355)
	R := float64(rCm) / 100.0
	a := float64(aCm) / 100.0
	th := float64(thetaDeg) * math.Pi / 180.0
	y := (R - a*a/R) * math.Sin(th)
	ans := fmt2(y)
	q := fmt.Sprintf("A transformação de Joukowski $z = \\zeta + a^2/\\zeta$ leva o círculo $|\\zeta| = R$ a uma elipse. Para $R = %d$ cm, $a = %d$ cm e $\\theta = %d$ graus, calcule a coordenada y transformada em m.", rCm, aCm, thetaDeg)
	ex := fmt.Sprintf("Em $\\zeta = R e^{i\\theta}$ a parte imaginária é $(R - a^2/R)\\sin\\theta = %s$ m.", ans)
	return mkProblem(cid, "iv_complex_joukowski_y", kp, q, ans, ex, meta("m", "L", "coordenada transversal com sinal", "plano complexo zeta transformado no plano físico z", "transformação conforme de Joukowski com círculo |zeta| = R", "a = R colapsa o círculo em uma placa plana"), map[string]string{
		"R_cm":      strconv.Itoa(rCm),
		"a_cm":      strconv.Itoa(aCm),
		"theta_deg": strconv.Itoa(thetaDeg),
	})
}

// 36. fluids.iv.kutta_joukowski

func genKuttaKP1(cid string, kp int) generator.Problem {
	// Kutta-Joukowski lift per span L' = rho U Gamma.
	rho := limit(700, 1300)
	u := limit(1, 100)
	gammaHund := limit(100, 50000)
	gamma := float64(gammaHund) / 100.0
	lift := float64(rho) * float64(u) * gamma
	ans := fmt2(lift)
	q := fmt.Sprintf("Ar de densidade %d kg/m³ escoa a %d m/s em torno de uma asa bidimensional com circulação %s m²/s. Calcule a sustentação de Kutta-Joukowski por unidade de envergadura em N/m.", rho, u, fmt2(gamma))
	ex := fmt.Sprintf("O teorema de Kutta-Joukowski fornece $L' = \\rho U \\Gamma = %s$ N/m.", ans)
	return mkProblem(cid, "iv_kutta_lift_per_span", kp, q, ans, ex, meta("N/m", "M T^-2", "sustentação positiva para circulação positiva", "seção de aerofólio bidimensional", "escoamento estacionário incompressível não viscoso com circulação não nula", "gama = 0 resulta em sustentação nula"), map[string]string{
		"rho_kgm3":  strconv.Itoa(rho),
		"U_ms":      strconv.Itoa(u),
		"Gamma_m2s": fmt2(gamma),
	})
}

func genKuttaKP2(cid string, kp int) generator.Problem {
	// Cylinder with circulation satisfying Kutta condition: Gamma = 4 pi U R sin alpha.
	u := limit(1, 50)
	rCm := limit(1, 100)
	alphaDeg := limit(1, 60)
	U := float64(u)
	R := float64(rCm) / 100.0
	alpha := float64(alphaDeg) * math.Pi / 180.0
	gamma := 4.0 * math.Pi * U * R * math.Sin(alpha)
	ans := fmt2(gamma)
	q := fmt.Sprintf("Um cilindro circular de raio %d cm está imerso em um escoamento uniforme de %d m/s com ângulo de ataque de %d graus. A circulação é ajustada de modo que o ponto de estagnação traseiro satisfaça a condição de Kutta. Usando $\\Gamma = 4\\pi U R\\sin\\alpha$, calcule a circulação em m²/s.", rCm, u, alphaDeg)
	ex := fmt.Sprintf("A condição de Kutta em um cilindro em rotação fornece $\\Gamma = 4\\pi U R\\sin\\alpha = %s$ m²/s.", ans)
	return mkProblem(cid, "iv_kutta_cylinder_circulation", kp, q, ans, ex, meta("m²/s", "L² T^-1", "circulação positiva para ângulo de ataque positivo", "superfície cilíndrica polar com ângulo de corrente livre alfa", "escoamento potencial não viscoso em torno de um cilindro circular", "alfa = 0 resulta em circulação nula"), map[string]string{
		"U_ms":      strconv.Itoa(u),
		"R_cm":      strconv.Itoa(rCm),
		"alpha_deg": strconv.Itoa(alphaDeg),
	})
}

func genKuttaKP3(cid string, kp int) generator.Problem {
	// Thin-airfoil lift per span with C_L = 2 pi sin alpha: L' = pi rho U^2 c sin alpha.
	rho := limit(800, 1300)
	u := limit(1, 100)
	cTenth := limit(10, 500)
	alphaDeg := limit(1, 20)
	c := float64(cTenth) / 10.0
	alpha := float64(alphaDeg) * math.Pi / 180.0
	lift := math.Pi * float64(rho) * float64(u) * float64(u) * c * math.Sin(alpha)
	ans := fmt2(lift)
	q := fmt.Sprintf("Um aerofólio fino de corda %s m está a %d graus de ângulo de ataque em ar de densidade %d kg/m³ escoando a %d m/s. Usando o coeficiente de sustentação do aerofólio fino $C_L = 2\\pi\\sin\\alpha$, calcule a sustentação por unidade de envergadura em N/m.", fmt2(c), alphaDeg, rho, u)
	ex := fmt.Sprintf("A sustentação por envergadura é $L' = \\frac{1}{2}\\rho U^2 c C_L = \\pi\\rho U^2 c\\sin\\alpha = %s$ N/m.", ans)
	return mkProblem(cid, "iv_kutta_thin_airfoil_lift", kp, q, ans, ex, meta("N/m", "M T^-2", "sustentação positiva para ângulo de ataque positivo", "seção de aerofólio fino bidimensional", "escoamento não viscoso de aerofólio fino com incidência pequena", "alfa = 0 resulta em sustentação nula"), map[string]string{
		"rho_kgm3":  strconv.Itoa(rho),
		"U_ms":      strconv.Itoa(u),
		"chord_m":   fmt2(c),
		"alpha_deg": strconv.Itoa(alphaDeg),
	})
}

// 37. fluids.iv.navier_stokes

func genNavierStokesKP1(cid string, kp int) generator.Problem {
	// x-momentum acceleration: a = -(1/rho) dp/dx + (mu/rho) d2u/dy2.
	rho := limit(700, 1300)
	dpdx := limit(-50000, 50000)
	muMPas := limit(1, 500)
	d2uHund := limit(-10000, 10000)
	d2u := float64(d2uHund) / 100.0
	mu := float64(muMPas) * 1e-3
	a := -float64(dpdx)/float64(rho) + mu/float64(rho)*d2u
	ans := fmt2(a)
	q := fmt.Sprintf("Um fluido newtoniano de densidade %d kg/m³ e viscosidade %d mPa s tem gradiente de pressão $dp/dx = %d$ Pa/m e curvatura de velocidade $d^2u/dy^2 = %s$ 1/(m s). Calcule a aceleração em x em m/s² a partir da equação de Navier-Stokes.", rho, muMPas, dpdx, fmt2(d2u))
	ex := fmt.Sprintf("A equação de quantidade de movimento em x fornece $a_x = -(1/\\rho)dp/dx + (\\mu/\\rho)d^2u/dy^2 = %s$ m/s².", ans)
	return mkProblem(cid, "iv_navier_stokes_accel", kp, q, ans, ex, meta("m s^-2", "L T^-2", "positiva ao longo do x crescente", "escoamento cisalhante cartesiano bidimensional", "fluido newtoniano incompressível com viscosidade constante", "gradiente de pressão nulo e curvatura nula resultam em aceleração nula"), map[string]string{
		"rho_kgm3":  strconv.Itoa(rho),
		"dpdx_Pam":  strconv.Itoa(dpdx),
		"mu_mPas":   strconv.Itoa(muMPas),
		"d2u_invms": fmt2(d2u),
	})
}

func genNavierStokesKP2(cid string, kp int) generator.Problem {
	// Kinematic viscosity nu = mu / rho in mm^2/s.
	muMPas := limit(1, 1000)
	rho := limit(500, 2000)
	nuMm2 := float64(muMPas) / float64(rho)
	ans := fmt3(nuMm2)
	q := fmt.Sprintf("Um fluido newtoniano tem viscosidade dinâmica %d mPa s e densidade %d kg/m³. Calcule sua viscosidade cinemática em mm²/s.", muMPas, rho)
	ex := fmt.Sprintf("A viscosidade cinemática é $\\nu = \\mu/\\rho = (%d\\times 10^{-3})/%d = %s$ mm²/s.", muMPas, rho, ans)
	return mkProblem(cid, "iv_navier_stokes_kinematic_viscosity", kp, q, ans, ex, meta("mm²/s", "L² T^-1", "viscosidade cinemática positiva", "propriedade do material em um ponto", "fluido newtoniano com densidade e viscosidade constantes", "mu -> 0 resulta em viscosidade cinemática nula"), map[string]string{
		"mu_mPas":  strconv.Itoa(muMPas),
		"rho_kgm3": strconv.Itoa(rho),
	})
}

func genNavierStokesKP3(cid string, kp int) generator.Problem {
	// Kinematic viscosity from shear stress and shear rate: nu = tau/(rho gamma).
	tau := limit(1, 500)
	gamma := limit(1, 1000)
	rho := limit(500, 2000)
	nuMm2 := float64(tau) / float64(gamma) / float64(rho) * 1e6
	ans := fmt2(nuMm2)
	q := fmt.Sprintf("Em cisalhamento simples, um fluido newtoniano de densidade %d kg/m³ suporta tensão de cisalhamento %d Pa a uma taxa de cisalhamento %d 1/s. Usando $\\mu = \\tau/\\dot\\gamma$ e $\\nu = \\mu/\\rho$, calcule a viscosidade cinemática em mm²/s.", rho, tau, gamma)
	ex := fmt.Sprintf("A viscosidade dinâmica é $%s$ Pa s e $\\nu = \\mu/\\rho = %s$ mm²/s.", fmt4(float64(tau)/float64(gamma)), ans)
	return mkProblem(cid, "iv_navier_stokes_viscosity_from_shear", kp, q, ans, ex, meta("mm²/s", "L² T^-1", "viscosidade cinemática positiva", "ponto material em cisalhamento simples", "fluido newtoniano em cisalhamento simples estacionário", "tau -> 0 resulta em viscosidade nula"), map[string]string{
		"tau_Pa":     strconv.Itoa(tau),
		"gamma_invs": strconv.Itoa(gamma),
		"rho_kgm3":   strconv.Itoa(rho),
	})
}

// 38. fluids.iv.couette_poiseuille

func genCouettePoiseuilleKP1(cid string, kp int) generator.Problem {
	// Plane Couette velocity u = U y/h.
	uHund := limit(10, 1000)
	hMm := limit(1, 100)
	yMm := limit(0, hMm)
	U := float64(uHund) / 100.0
	u := U * float64(yMm) / float64(hMm)
	ans := fmt3(u)
	q := fmt.Sprintf("O escoamento de Couette plano de velocidade %s m/s ocupa uma folga de %d mm entre placas paralelas. Calcule a velocidade do fluido em m/s a %d mm da placa estacionária.", fmt2(U), hMm, yMm)
	ex := fmt.Sprintf("O perfil linear é $u(y) = U y/h = %s \\times %d/%d = %s$ m/s.", fmt2(U), yMm, hMm, ans)
	return mkProblem(cid, "iv_couette_plane_velocity", kp, q, ans, ex, meta("m/s", "L T^-1", "positivo ao longo da placa móvel", "coordenada transversal unidimensional da folga y", "escoamento de Couette plano laminar estacionário sem gradiente de pressão", "y = h dá u = U"), map[string]string{
		"U_ms": fmt2(U),
		"h_mm": strconv.Itoa(hMm),
		"y_mm": strconv.Itoa(yMm),
	})
}

func genCouettePoiseuilleKP2(cid string, kp int) generator.Problem {
	// Plane Poiseuille maximum velocity u_max = h^2 dp /(8 mu L).
	hMm := limit(1, 100)
	dpKPa := limit(1, 500)
	muMPas := limit(1, 500)
	lTenth := limit(1, 1000)
	h := float64(hMm) * 1e-3
	dp := float64(dpKPa) * 1e3
	mu := float64(muMPas) * 1e-3
	L := float64(lTenth) / 10.0
	umax := h * h * dp / (8.0 * mu * L)
	ans := fmt3(umax)
	q := fmt.Sprintf("Um líquido newtoniano de viscosidade %d mPa s é forçado entre placas paralelas separadas por %d mm por uma queda de pressão de %d kPa ao longo de %s m. Calcule a velocidade máxima em m/s para o escoamento de Poiseuille plano.", muMPas, hMm, dpKPa, fmt2(L))
	ex := fmt.Sprintf("A velocidade na linha central é $u_{max} = h^2\\Delta p/(8\\mu L) = %s$ m/s.", ans)
	return mkProblem(cid, "iv_poiseuille_plane_max_velocity", kp, q, ans, ex, meta("m/s", "L T^-1", "positiva ao longo da queda de pressão", "coordenada transversal entre placas paralelas", "escoamento de Poiseuille plano laminar completamente desenvolvido", "delta p = 0 dá velocidade nula"), map[string]string{
		"h_mm":    strconv.Itoa(hMm),
		"dp_kPa":  strconv.Itoa(dpKPa),
		"mu_mPas": strconv.Itoa(muMPas),
		"L_m":     fmt2(L),
	})
}

func genCouettePoiseuilleKP3(cid string, kp int) generator.Problem {
	// Hagen-Poiseuille pipe flow Q = pi R^4 dp /(8 mu L), in mL/s.
	dMm := limit(1, 100)
	dpKPa := limit(1, 500)
	muMPas := limit(1, 500)
	lTenth := limit(1, 1000)
	R := float64(dMm) * 1e-3 / 2.0
	dp := float64(dpKPa) * 1e3
	mu := float64(muMPas) * 1e-3
	L := float64(lTenth) / 10.0
	QmLs := math.Pi * math.Pow(R, 4) * dp / (8.0 * mu * L) * 1e6
	ans := fmt2(QmLs)
	q := fmt.Sprintf("Um tubo circular de diâmetro %d mm transporta um líquido newtoniano de viscosidade %d mPa s ao longo de um comprimento de %s m sob uma queda de pressão de %d kPa. Calcule a vazão de Hagen-Poiseuille em mL/s.", dMm, muMPas, fmt2(L), dpKPa)
	ex := fmt.Sprintf("O escoamento de Hagen-Poiseuille dá $Q = \\pi R^4\\Delta p/(8\\mu L) = %s$ mL/s.", ans)
	return mkProblem(cid, "iv_poiseuille_pipe_flow_rate", kp, q, ans, ex, meta("mL/s", "L³ T^-1", "positiva ao longo da queda de pressão", "coordenada radial r do tubo com simetria axial", "escoamento laminar newtoniano em tubo completamente desenvolvido", "diâmetro -> 0 dá vazão nula"), map[string]string{
		"d_mm":    strconv.Itoa(dMm),
		"dp_kPa":  strconv.Itoa(dpKPa),
		"mu_mPas": strconv.Itoa(muMPas),
		"L_m":     fmt2(L),
	})
}

// 39. fluids.iv.vorticity_transport

func genVorticityTransportKP1(cid string, kp int) generator.Problem {
	// Vortex stretching term: a * omega_z.
	omega := limit(1, 500)
	gradHund := limit(1, 2000)
	a := float64(gradHund) / 100.0
	stretch := float64(omega) * a
	ans := fmt2(stretch)
	q := fmt.Sprintf("Um tubo de vórtice alinhado com o eixo z tem vorticidade %d 1/s e está em um campo de velocidade com gradiente axial $\\partial w/\\partial z = %s$ 1/s. Calcule a contribuição do estiramento de vórtice $(\\omega\\cdot\\nabla)u$ em 1/s².", omega, fmt2(a))
	ex := fmt.Sprintf("Para vorticidade axial o termo de estiramento é $\\omega_z\\,\\partial w/\\partial z = %s$ 1/s².", ans)
	return mkProblem(cid, "iv_vorticity_stretching", kp, q, ans, ex, meta("s^-2", "T^-2", "estiramento positivo amplifica a vorticidade", "tubo de vórtice alinhado com o eixo z", "escoamento incompressível invíscido ou viscoso com deformação axial", "gradiente axial nulo dá estiramento nulo"), map[string]string{
		"omega_invs": strconv.Itoa(omega),
		"dw_dz_invs": fmt2(a),
	})
}

func genVorticityTransportKP2(cid string, kp int) generator.Problem {
	// Viscous decay of Fourier vorticity mode: omega/omega0 = exp(-nu k^2 t).
	nuMm2 := limit(1, 100)
	k := limit(1, 200)
	tMs := limit(1, 2000)
	nu := float64(nuMm2) * 1e-6
	exponent := nu * float64(k*k) * (float64(tMs) * 1e-3)
	frac := 100.0 * math.Exp(-exponent)
	ans := fmt2(frac)
	q := fmt.Sprintf("Um modo de vorticidade $\\omega = \\omega_0\\sin(k y)$ decai por difusão viscosa em um fluido com viscosidade cinemática %d mm²/s. Para número de onda %d 1/m, calcule a porcentagem da vorticidade inicial restante após %d ms.", nuMm2, k, tMs)
	ex := fmt.Sprintf("O fator de decaimento é $\\exp(-\\nu k^2 t) = \\exp(-%s)$, restando %s por cento.", fmt3(exponent), ans)
	return mkProblem(cid, "iv_vorticity_viscous_decay", kp, q, ans, ex, meta("%", "1", "fração restante não negativa", "modo de Fourier unidimensional em y", "difusão de vorticidade linear com viscosidade constante", "t -> infinito dá vorticidade restante nula"), map[string]string{
		"nu_mm2s": strconv.Itoa(nuMm2),
		"k_invm":  strconv.Itoa(k),
		"t_ms":    strconv.Itoa(tMs),
	})
}

func genVorticityTransportKP3(cid string, kp int) generator.Problem {
	// Viscous vorticity diffusion time t = L^2 / nu.
	lMm := limit(1, 1000)
	nuMm2 := limit(1, 1000)
	timeS := float64(lMm*lMm) / float64(nuMm2)
	ans := fmt3(timeS)
	q := fmt.Sprintf("Uma camada de cisalhamento de espessura %d mm difunde em um fluido com viscosidade cinemática %d mm²/s. Estime o tempo de difusão viscosa de vorticidade $t = L^2/\\nu$ em s.", lMm, nuMm2)
	ex := fmt.Sprintf("Usando unidades mm consistentes, $t = L^2/\\nu = %d^2/%d = %s$ s.", lMm, nuMm2, ans)
	return mkProblem(cid, "iv_vorticity_diffusion_time", kp, q, ans, ex, meta("s", "T", "tempo de difusão positivo", "espessura L de camada de cisalhamento unidimensional", "difusão viscosa dominada pela viscosidade cinemática", "nu -> infinito dá tempo de difusão nulo"), map[string]string{
		"L_mm":    strconv.Itoa(lMm),
		"nu_mm2s": strconv.Itoa(nuMm2),
	})
}

// 40. fluids.iv.stokes_creeping

func genStokesKP1(cid string, kp int) generator.Problem {
	// Stokes drag F = 6 pi mu R U, in nN.
	muMPas := limit(1, 500)
	rMm := limit(1, 100)
	uMms := limit(1, 500)
	F := 6.0 * math.Pi * float64(muMPas) * float64(rMm) * float64(uMms)
	ans := fmt2(F)
	q := fmt.Sprintf("Uma esfera de raio %d mm se move a %d mm/s através de um líquido newtoniano de viscosidade %d mPa s. Calcule a força de arrasto de Stokes em nN.", rMm, uMms, muMPas)
	ex := fmt.Sprintf("O arrasto de Stokes é $F = 6\\pi\\mu R U = %s$ nN usando unidades consistentes de mm e mPa s.", ans)
	return mkProblem(cid, "iv_stokes_drag_sphere", kp, q, ans, ex, meta("nN", "M L T^-2", "arrasto positivo oposto ao movimento", "esfera em fluido quiescente ilimitado", "escoamento rasteiro de Stokes com Re << 1", "U = 0 dá arrasto nulo"), map[string]string{
		"mu_mPas": strconv.Itoa(muMPas),
		"R_mm":    strconv.Itoa(rMm),
		"U_mms":   strconv.Itoa(uMms),
	})
}

func genStokesKP2(cid string, kp int) generator.Problem {
	// Terminal settling speed U = 2 R^2 (drho) g / (9 mu), in mm/s.
	rHund := limit(10, 300)
	deltaRho := limit(100, 3000)
	muMPas := limit(1, 500)
	Rmm := float64(rHund) / 100.0
	Umm := 2.0 * Rmm * Rmm * float64(deltaRho) * gravity / (9.0 * float64(muMPas))
	ans := fmt2(Umm)
	q := fmt.Sprintf("Uma pequena esfera de raio %s mm tem excesso de densidade %d kg/m³ em relação a um líquido de viscosidade %d mPa s. Usando sedimentação de Stokes com $g = 9.81$ m/s², calcule a velocidade terminal em mm/s.", fmt2(Rmm), deltaRho, muMPas)
	ex := fmt.Sprintf("Equilibrando peso menos empuxo contra o arrasto de Stokes obtém-se $U = 2R^2(\\Delta\\rho)g/(9\\mu) = %s$ mm/s.", ans)
	return mkProblem(cid, "iv_stokes_terminal_settling", kp, q, ans, ex, meta("mm/s", "L T^-1", "sedimentação descendente positiva", "sedimentação vertical de uma pequena esfera", "escoamento rasteiro ao redor de uma esfera rígida em baixo número de Reynolds", "excesso de densidade nulo resulta em velocidade de sedimentação nula"), map[string]string{
		"R_mm":      fmt2(Rmm),
		"drho_kgm3": strconv.Itoa(deltaRho),
		"mu_mPas":   strconv.Itoa(muMPas),
	})
}

func genStokesKP3(cid string, kp int) generator.Problem {
	// Creeping flow past a sphere: u_r = U cos theta [1 - 3R/(2r) + R^3/(2r^3)].
	uMms := limit(1, 500)
	rMm := limit(1, 100)
	rrMm := rMm + limit(1, 200)
	thetaDeg := limit(0, 80)
	U := float64(uMms)
	R := float64(rMm)
	r := float64(rrMm)
	th := float64(thetaDeg) * math.Pi / 180.0
	ratio := R / r
	ur := U * math.Cos(th) * (1.0 - 1.5*ratio + 0.5*ratio*ratio*ratio)
	ans := fmt2(ur)
	q := fmt.Sprintf("O escoamento de Stokes com velocidade %d mm/s passa por uma esfera de raio %d mm. Calcule a componente radial da velocidade em mm/s em r = %d mm e ângulo polar %d graus a partir do eixo a montante.", uMms, rMm, rrMm, thetaDeg)
	ex := fmt.Sprintf("A velocidade radial de Stokes é $u_r = U\\cos\\theta[1 - \\frac{3R}{2r} + \\frac{R^3}{2r^3}] = %s$ mm/s.", ans)
	return mkProblem(cid, "iv_stokes_sphere_radial", kp, q, ans, ex, meta("mm/s", "L T^-1", "positiva radialmente para fora", "coordenadas polares esféricas ao redor da esfera", "escoamento de Stokes axissimétrico em torno de uma esfera rígida", "r -> infinito faz a velocidade radial tender a U cos theta"), map[string]string{
		"U_mms":     strconv.Itoa(uMms),
		"R_mm":      strconv.Itoa(rMm),
		"r_mm":      strconv.Itoa(rrMm),
		"theta_deg": strconv.Itoa(thetaDeg),
	})
}
