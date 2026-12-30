package continuumfluids

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 11. fluids.cons.reynolds_transport

func genReynoldsTransportKP1(cid string, kp int) generator.Problem {
	// Steady control volume: d/dt integral = rho Q (h_in - h_out).
	rho := limit(800, 1200)
	qLs := limit(1, 500)
	hIn := limit(100, 1000)
	hOut := limit(10, 900)
	rateKW := float64(rho) * (float64(qLs) / 1000.0) * float64(hIn-hOut)
	ans := fmt2(rateKW)
	q := fmt.Sprintf("Água em regime permanente com densidade %d kg/m³ entra em um volume de controle a %d L/s com entalpia específica %d kJ/kg e sai com entalpia específica %d kJ/kg. Usando o teorema de transporte de Reynolds para energia, calcule a taxa líquida de variação de entalpia armazenada no volume de controle em kW.", rho, qLs, hIn, hOut)
	ex := fmt.Sprintf("Para um volume de controle em regime permanente, a taxa de transporte é $\\dot H = \\rho Q (h_{in} - h_{out}) = %d \\times %s \\times (%d - %d) = %s$ kW.", rho, fmt3(float64(qLs)/1000.0), hIn, hOut, ans)
	return mkProblem(cid, "cons_rtt_scalar_enthalpy", kp, q, ans, ex, meta("kW", "M L² T^-3", "fluxo líquido de energia positivo para dentro", "volume de controle fixo", "escoamento incompressível em regime permanente com estados de entrada e saída uniformes", "entalpias de entrada e saída iguais resultam em transporte líquido nulo"), map[string]string{
		"rho_kgm3":   strconv.Itoa(rho),
		"Q_Ls":       strconv.Itoa(qLs),
		"h_in_kJkg":  strconv.Itoa(hIn),
		"h_out_kJkg": strconv.Itoa(hOut),
	})
}

func genReynoldsTransportKP2(cid string, kp int) generator.Problem {
	// Mass balance of control volume: dm/dt = rho (Q_in - Q_out).
	rho := limit(800, 1200)
	qIn := limit(1, 500)
	qOut := limit(1, 500)
	dmdt := float64(rho) * (float64(qIn) - float64(qOut)) / 1000.0
	ans := fmt3(dmdt)
	q := fmt.Sprintf("Um líquido incompressível de densidade %d kg/m³ entra em um volume de controle rígido a %d L/s e sai a %d L/s. Calcule a taxa de variação da massa dentro do volume de controle em kg/s.", rho, qIn, qOut)
	ex := fmt.Sprintf("O balanço de massa do volume de controle fornece $dm/dt = \\rho(Q_{in} - Q_{out}) = %d \\times (%s - %s) = %s$ kg/s.", rho, fmt3(float64(qIn)/1000.0), fmt3(float64(qOut)/1000.0), ans)
	return mkProblem(cid, "cons_rtt_mass_imbalance", kp, q, ans, ex, meta("kg/s", "M T^-1", "acúmulo positivo de massa", "volume de controle fixo", "líquido incompressível com densidade uniforme", "vazões de entrada e saída iguais resultam em massa estacionária"), map[string]string{
		"rho_kgm3": strconv.Itoa(rho),
		"Q_in_Ls":  strconv.Itoa(qIn),
		"Q_out_Ls": strconv.Itoa(qOut),
	})
}

func genReynoldsTransportKP3(cid string, kp int) generator.Problem {
	// Flux through inclined area: Q = U A cos(theta).
	uHund := limit(100, 5000)
	aTenth := limit(10, 5000)
	thetaDeg := limit(1, 85)
	U := float64(uHund) / 100.0
	A := float64(aTenth) / 100.0
	th := float64(thetaDeg) * math.Pi / 180.0
	qflux := U * A * math.Cos(th)
	ans := fmt3(qflux)
	q := fmt.Sprintf("Um escoamento uniforme de velocidade %s m/s atravessa uma superfície plana de área %s m². A velocidade faz %d graus com a normal externa da superfície. Calcule o fluxo volumétrico através da superfície em m³/s.", fmt2(U), fmt2(A), thetaDeg)
	ex := fmt.Sprintf("A integral de fluxo é $Q = \\int \\mathbf{u}\\cdot\\mathbf{n}\\,dA = U A \\cos\\theta = %s \\times %s \\times \\cos(%d^\\circ) = %s$ m³/s.", fmt2(U), fmt2(A), thetaDeg, ans)
	return mkProblem(cid, "cons_rtt_inclined_flux", kp, q, ans, ex, meta("m³/s", "L³ T^-1", "fluxo externo positivo", "superfície plana com vetor unitário normal externo", "velocidade uniforme através de uma superfície plana", "theta = 90 graus resulta em fluxo rasante nulo"), map[string]string{
		"U_ms":      fmt2(U),
		"A_m2":      fmt2(A),
		"theta_deg": strconv.Itoa(thetaDeg),
	})
}

// 12. fluids.cons.mass_continuity

func genMassContinuityKP1(cid string, kp int) generator.Problem {
	// Incompressible pipe continuity: v2 = v1 (d1/d2)^2.
	d1Mm := limit(20, 300)
	d2Mm := limit(10, 250)
	v1Hund := limit(100, 5000)
	v1 := float64(v1Hund) / 100.0
	v2 := v1 * math.Pow(float64(d1Mm)/float64(d2Mm), 2)
	ans := fmt2(v2)
	q := fmt.Sprintf("Água escoa em regime permanente por um tubo cujo diâmetro contrai de %d mm para %d mm. A velocidade de entrada é %s m/s. Calcule a velocidade de saída em m/s.", d1Mm, d2Mm, fmt2(v1))
	ex := fmt.Sprintf("A conservação de massa para escoamento incompressível fornece $A_1 v_1 = A_2 v_2$, então $v_2 = v_1(d_1/d_2)^2 = %s \\times (%d/%d)^2 = %s$ m/s.", fmt2(v1), d1Mm, d2Mm, ans)
	return mkProblem(cid, "cons_continuity_pipe_area", kp, q, ans, ex, meta("m/s", "L T^-1", "velocidade positiva a jusante", "tubo de corrente unidimensional", "escoamento incompressível em regime permanente com seções uniformes", "d1 = d2 resulta em v2 = v1"), map[string]string{
		"d1_mm": strconv.Itoa(d1Mm),
		"d2_mm": strconv.Itoa(d2Mm),
		"v1_ms": fmt2(v1),
	})
}

func genMassContinuityKP2(cid string, kp int) generator.Problem {
	// Divergence of linear velocity field: div u = a + b + c.
	aHund := limit(-100, 100)
	bHund := limit(-100, 100)
	cHund := limit(-100, 100)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	c := float64(cHund) / 100.0
	div := a + b + c
	ans := fmt3(div)
	q := fmt.Sprintf("Um campo de velocidade compressível tem componentes $u = %s x$, $v = %s y$ e $w = %s z$ em m/s. Calcule sua taxa de dilatação volumétrica $\\nabla\\cdot\\mathbf{u}$ em 1/s.", fmt2(a), fmt2(b), fmt2(c))
	ex := fmt.Sprintf("O divergente de um campo linear diagonal é $a + b + c = %s + %s + %s = %s$ 1/s.", fmt2(a), fmt2(b), fmt2(c), ans)
	return mkProblem(cid, "cons_continuity_divergence", kp, q, ans, ex, meta("s^-1", "T^-1", "taxa de expansão positiva", "coordenadas cartesianas tridimensionais", "campo de velocidade linear suave", "a + b + c = 0 resulta em movimento incompressível"), map[string]string{
		"a_inv_s": fmt2(a),
		"b_inv_s": fmt2(b),
		"c_inv_s": fmt2(c),
	})
}

func genMassContinuityKP3(cid string, kp int) generator.Problem {
	// Unsteady tank density rate: drho/dt = (m_in - m_out)/V.
	volM3 := limit(1, 100)
	mInHund := limit(1, 10000)
	mOutHund := limit(0, 9000)
	mIn := float64(mInHund) / 100.0
	mOut := float64(mOutHund) / 100.0
	rate := (mIn - mOut) / float64(volM3)
	ans := fmt4(rate)
	q := fmt.Sprintf("Um tanque bem misturado de volume %d m³ recebe %s kg/s de fluido e descarrega %s kg/s. Assumindo densidade uniforme dentro do tanque, calcule a taxa de variação da densidade em kg/(m³ s).", volM3, fmt2(mIn), fmt2(mOut))
	ex := fmt.Sprintf("A conservação de massa para o tanque fornece $d\\rho/dt = (\\dot m_{in} - \\dot m_{out})/V = (%s - %s)/%d = %s$ kg/(m³ s).", fmt2(mIn), fmt2(mOut), volM3, ans)
	return mkProblem(cid, "cons_continuity_tank_density", kp, q, ans, ex, meta("kg m^-3 s^-1", "M L^-3 T^-1", "acúmulo positivo de densidade", "volume de controle bem misturado", "tanque de densidade uniforme com vazões mássicas prescritas", "vazões mássicas de entrada e saída iguais resultam em densidade constante"), map[string]string{
		"V_m3":      strconv.Itoa(volM3),
		"m_in_kgs":  fmt2(mIn),
		"m_out_kgs": fmt2(mOut),
	})
}

// 13. fluids.cons.cauchy_stress

func genCauchyStressKP1(cid string, kp int) generator.Problem {
	// Traction magnitude on plane with normal angle for symmetric 2D stress.
	a := limit(-50, 100)
	b := limit(-50, 100)
	d := limit(-50, 100)
	thetaDeg := limit(0, 85)
	th := float64(thetaDeg) * math.Pi / 180.0
	tx := float64(a)*math.Cos(th) + float64(b)*math.Sin(th)
	ty := float64(b)*math.Cos(th) + float64(d)*math.Sin(th)
	mag := math.Hypot(tx, ty)
	ans := fmt2(mag)
	q := fmt.Sprintf("Um estado plano de tensões tem componentes cartesianas $\\sigma_{xx} = %d$ MPa, $\\sigma_{yy} = %d$ MPa e $\\sigma_{xy} = %d$ MPa. Calcule o módulo do vetor de tração em um plano cujo vetor normal unitário faz %d graus com o eixo x, em MPa.", a, d, b, thetaDeg)
	ex := fmt.Sprintf("Com $\\mathbf{t} = \\sigma\\mathbf{n}$, as componentes são $(%d\\cos\\theta + %d\\sin\\theta,\\, %d\\cos\\theta + %d\\sin\\theta)$, cujo módulo é %s MPa.", a, b, b, d, ans)
	return mkProblem(cid, "cons_cauchy_traction_magnitude", kp, q, ans, ex, meta("MPa", "M L^-1 T^-2", "tração positiva no tensor de tensões", "plano bidimensional com vetor normal unitário rotacionado", "tensor de tensões de Cauchy simétrico", "as normais dos planos principais fornecem os módulos das trações principais"), map[string]string{
		"sxx_MPa":   strconv.Itoa(a),
		"syy_MPa":   strconv.Itoa(d),
		"sxy_MPa":   strconv.Itoa(b),
		"theta_deg": strconv.Itoa(thetaDeg),
	})
}

func genCauchyStressKP2(cid string, kp int) generator.Problem {
	// Normal stress on plane: sigma_n = a cos^2 + 2b sin cos + d sin^2.
	a := limit(-50, 100)
	b := limit(-50, 100)
	d := limit(-50, 100)
	thetaDeg := limit(0, 85)
	th := float64(thetaDeg) * math.Pi / 180.0
	sn := float64(a)*math.Cos(th)*math.Cos(th) + 2*float64(b)*math.Sin(th)*math.Cos(th) + float64(d)*math.Sin(th)*math.Sin(th)
	ans := fmt2(sn)
	q := fmt.Sprintf("Um estado plano de tensões tem $\\sigma_{xx} = %d$ MPa, $\\sigma_{yy} = %d$ MPa e $\\sigma_{xy} = %d$ MPa. Calcule a componente normal da tração $\\sigma_n = \\mathbf{t}\\cdot\\mathbf{n}$ em um plano com vetor normal unitário a %d graus do eixo x, em MPa.", a, d, b, thetaDeg)
	ex := fmt.Sprintf("Projetando a tração sobre a normal, obtém-se $\\sigma_n = \\sigma_{xx}\\cos^2\\theta + 2\\sigma_{xy}\\sin\\theta\\cos\\theta + \\sigma_{yy}\\sin^2\\theta = %s$ MPa.", ans)
	return mkProblem(cid, "cons_cauchy_normal_traction", kp, q, ans, ex, meta("MPa", "M L^-1 T^-2", "tração positiva", "estado plano de tensões com normal rotacionada", "tensor de tensões de Cauchy simétrico", "theta = 0 e 90 graus recuperam as tensões diagonais"), map[string]string{
		"sxx_MPa":   strconv.Itoa(a),
		"syy_MPa":   strconv.Itoa(d),
		"sxy_MPa":   strconv.Itoa(b),
		"theta_deg": strconv.Itoa(thetaDeg),
	})
}

func genCauchyStressKP3(cid string, kp int) generator.Problem {
	// Hydrostatic pressure p = -tr(sigma)/3 for diagonal stress.
	a := limit(-100, 500)
	b := limit(-100, 500)
	c := limit(-100, 500)
	p := -float64(a+b+c) / 3.0
	ans := fmt2(p)
	q := fmt.Sprintf("Um elemento de fluido tem componentes diagonais do tensor de tensões de Cauchy $\\sigma_{xx} = %d$ kPa, $\\sigma_{yy} = %d$ kPa e $\\sigma_{zz} = %d$ kPa com componentes cisalhantes nulas. Calcule a pressão mecânica $p = -\\operatorname{tr}(\\sigma)/3$ em kPa.", a, b, c)
	ex := fmt.Sprintf("O traço é $%d + %d + %d = %d$ kPa, então a pressão mecânica é %s kPa.", a, b, c, a+b+c, ans)
	return mkProblem(cid, "cons_cauchy_hydrostatic_pressure", kp, q, ans, ex, meta("kPa", "M L^-1 T^-2", "compressão positiva da pressão", "eixos principais de tensão tridimensionais", "tensão simétrica com cisalhamento nulo", "compressão isotrópica sigma = -p I fornece p"), map[string]string{
		"sxx_kPa": strconv.Itoa(a),
		"syy_kPa": strconv.Itoa(b),
		"szz_kPa": strconv.Itoa(c),
	})
}

// 14. fluids.cons.cauchy_momentum

func genCauchyMomentumKP1(cid string, kp int) generator.Problem {
	// a = body - (1/rho) dp/dx.
	rho := limit(700, 1300)
	dpdx := limit(-50000, 50000)
	body := limit(0, 20)
	a := float64(body) - float64(dpdx)/float64(rho)
	ans := fmt2(a)
	q := fmt.Sprintf("Um fluido unidimensional de densidade %d kg/m³ tem aceleração de campo de %d m/s² e um gradiente de pressão $dp/dx = %d$ Pa/m. Usando a equação de Cauchy para o momento, calcule a aceleração do fluido em m/s².", rho, body, dpdx)
	ex := fmt.Sprintf("De $\\rho a = -dp/dx + \\rho b$ obtemos $a = b - (1/\\rho)dp/dx = %d - (%d)/%d = %s$ m/s².", body, dpdx, rho, ans)
	return mkProblem(cid, "cons_cauchy_momentum_accel", kp, q, ans, ex, meta("m s^-2", "L T^-2", "positiva ao longo do x crescente", "direção cartesiana unidimensional", "elemento de fluido suave invíscido ou viscoso sob força de campo", "dp/dx = rho b resulta em aceleração nula"), map[string]string{
		"rho_kgm3": strconv.Itoa(rho),
		"dpdx_Pam": strconv.Itoa(dpdx),
		"body_ms2": strconv.Itoa(body),
	})
}

func genCauchyMomentumKP2(cid string, kp int) generator.Problem {
	// Control-volume momentum force on a nozzle: F = rho Q (v2 - v1).
	rho := limit(800, 1200)
	qLs := limit(1, 500)
	v1Hund := limit(100, 3000)
	v2Hund := limit(100, 4000)
	v1 := float64(v1Hund) / 100.0
	v2 := float64(v2Hund) / 100.0
	f := float64(rho) * (float64(qLs) / 1000.0) * (v2 - v1)
	ans := fmt2(f)
	q := fmt.Sprintf("Um jato de água em regime permanente de densidade %d kg/m³ e vazão %d L/s entra em um bocal a %s m/s e sai a %s m/s. Calcule a força resultante exercida pelo fluido sobre o bocal em N ao longo da direção do escoamento.", rho, qLs, fmt2(v1), fmt2(v2))
	ex := fmt.Sprintf("O balanço de momento fornece $F = \\rho Q (v_2 - v_1) = %d \\times %s \\times (%s - %s) = %s$ N.", rho, fmt3(float64(qLs)/1000.0), fmt2(v2), fmt2(v1), ans)
	return mkProblem(cid, "cons_cauchy_momentum_jet_force", kp, q, ans, ex, meta("N", "M L T^-2", "positiva ao longo da velocidade de saída", "volume de controle unidimensional", "jato incompressível em regime permanente com cisalhamento de parede desprezível", "v2 = v1 resulta em força nula"), map[string]string{
		"rho_kgm3": strconv.Itoa(rho),
		"Q_Ls":     strconv.Itoa(qLs),
		"v1_ms":    fmt2(v1),
		"v2_ms":    fmt2(v2),
	})
}

func genCauchyMomentumKP3(cid string, kp int) generator.Problem {
	// Pressure-gradient acceleration in a conduit: a = dp/(rho L).
	dpKPa := limit(1, 500)
	rho := limit(700, 1300)
	lTenth := limit(1, 1000)
	L := float64(lTenth) / 10.0
	a := float64(dpKPa) * 1000.0 / (float64(rho) * L)
	ans := fmt2(a)
	q := fmt.Sprintf("Um líquido de densidade %d kg/m³ escoa por um tubo horizontal de comprimento %s m sob uma queda de pressão de %d kPa. Calcule a aceleração do gradiente de pressão em m/s².", rho, fmt2(L), dpKPa)
	ex := fmt.Sprintf("O balanço de momento axial fornece $a = \\Delta p/(\\rho L) = (%d\\times 10^3)/(%d \\times %s) = %s$ m/s².", dpKPa, rho, fmt2(L), ans)
	return mkProblem(cid, "cons_cauchy_momentum_pipe_accel", kp, q, ans, ex, meta("m s^-2", "L T^-2", "positiva ao longo da queda de pressão", "conduto horizontal unidimensional", "gradiente de pressão uniforme e densidade constante", "L -> infinito dá a -> 0"), map[string]string{
		"dp_kPa":   strconv.Itoa(dpKPa),
		"rho_kgm3": strconv.Itoa(rho),
		"L_m":      fmt2(L),
	})
}

// 15. fluids.cons.angular_symmetry

func genAngularSymKP1(cid string, kp int) generator.Problem {
	// Torque on a rotating fluid disk: T = 0.5 pi rho h R^4 alpha.
	rho := limit(800, 1200)
	rCm := limit(5, 100)
	hMm := limit(1, 100)
	alphaHund := limit(1, 1000)
	R := float64(rCm) / 100.0
	H := float64(hMm) / 1000.0
	alpha := float64(alphaHund) / 100.0
	torque := 0.5 * math.Pi * float64(rho) * H * math.Pow(R, 4) * alpha
	ans := fmt3(torque)
	q := fmt.Sprintf("Um disco cilíndrico sólido de fluido tem densidade %d kg/m³, raio %d cm e espessura %d mm. Calcule o torque em N m necessário para lhe dar uma aceleração angular de %s rad/s² em torno de seu eixo.", rho, rCm, hMm, fmt2(alpha))
	ex := fmt.Sprintf("O momento de inércia é $I = \\frac{1}{2}\\rho\\pi R^4 h$, então $T = I\\alpha = %s$ N m.", ans)
	return mkProblem(cid, "cons_angular_disk_torque", kp, q, ans, ex, meta("N m", "M L² T^-2", "torque positivo ao longo do eixo de rotação", "coordenadas cilíndricas axissimétricas", "disco de fluido em rotação rígida com densidade uniforme", "alpha -> 0 dá torque nulo"), map[string]string{
		"rho_kgm3":    strconv.Itoa(rho),
		"R_cm":        strconv.Itoa(rCm),
		"h_mm":        strconv.Itoa(hMm),
		"alpha_rads2": fmt2(alpha),
	})
}

func genAngularSymKP2(cid string, kp int) generator.Problem {
	// Symmetric shear component of stress matrix [[a,b],[c,d]].
	aHund := limit(-100, 100)
	bHund := limit(-100, 100)
	cHund := limit(-100, 100)
	dHund := limit(-100, 100)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	c := float64(cHund) / 100.0
	d := float64(dHund) / 100.0
	sym := (b + c) / 2.0
	ans := fmt2(sym)
	q := fmt.Sprintf("Um tensor de tensões tem componentes $\\sigma_{xx} = %s$ MPa, $\\sigma_{yy} = %s$ MPa, $\\sigma_{xy} = %s$ MPa e $\\sigma_{yx} = %s$ MPa. O balanço de momento angular exige a parte simétrica; calcule $(\\sigma_{xy} + \\sigma_{yx})/2$ em MPa.", fmt2(a), fmt2(d), fmt2(b), fmt2(c))
	ex := fmt.Sprintf("Faça a média das duas componentes de cisalhamento para obter $(%s + %s)/2 = %s$ MPa.", fmt2(b), fmt2(c), ans)
	return mkProblem(cid, "cons_angular_symmetric_shear", kp, q, ans, ex, meta("MPa", "M L^-1 T^-2", "tração positiva", "componentes de tensão cartesianas bidimensionais", "meio contínuo não polar com tensão de casal intrínseca nula", "sigma_xy = sigma_yx dá o valor comum de cisalhamento"), map[string]string{
		"sxx_MPa": fmt2(a),
		"syy_MPa": fmt2(d),
		"sxy_MPa": fmt2(b),
		"syx_MPa": fmt2(c),
	})
}

func genAngularSymKP3(cid string, kp int) generator.Problem {
	// Angular momentum of rotating fluid cylinder: L = 0.5 pi rho H R^4 omega.
	rho := limit(800, 1200)
	rCm := limit(5, 100)
	hCm := limit(5, 100)
	omegaHund := limit(1, 500)
	R := float64(rCm) / 100.0
	H := float64(hCm) / 100.0
	omega := float64(omegaHund) / 100.0
	angMom := 0.5 * math.Pi * float64(rho) * H * math.Pow(R, 4) * omega
	ans := fmt3(angMom)
	q := fmt.Sprintf("Um cilindro sólido de fluido tem densidade %d kg/m³, raio %d cm e altura %d cm. Ele gira como corpo rígido a %s rad/s em torno de seu eixo de simetria. Calcule seu momento angular em kg m²/s.", rho, rCm, hCm, fmt2(omega))
	ex := fmt.Sprintf("Para um cilindro sólido uniforme $I = \\frac{1}{2} m R^2 = \\frac{1}{2}\\rho\\pi R^4 H$, então $L = I\\omega = %s$ kg m²/s.", ans)
	return mkProblem(cid, "cons_angular_cylinder_momentum", kp, q, ans, ex, meta("kg m² s^-1", "M L² T^-1", "positivo ao longo do eixo de rotação", "coordenadas cilíndricas axissimétricas", "rotação de corpo rígido de fluido incompressível uniforme", "omega = 0 dá momento angular nulo"), map[string]string{
		"rho_kgm3":   strconv.Itoa(rho),
		"R_cm":       strconv.Itoa(rCm),
		"H_cm":       strconv.Itoa(hCm),
		"omega_rads": fmt2(omega),
	})
}

// 16. fluids.cons.principal_stresses

func genPrincipalStressKP1(cid string, kp int) generator.Problem {
	// Largest principal stress in 2D.
	a := limit(-100, 300)
	b := limit(-100, 100)
	c := limit(-100, 300)
	mean := float64(a+c) / 2.0
	rad := math.Hypot(float64(a-c)/2.0, float64(b))
	lmax := mean + rad
	ans := fmt2(lmax)
	q := fmt.Sprintf("Um estado de tensão bidimensional é $\\sigma = [[%d, %d], [%d, %d]]$ em MPa. Calcule a maior tensão principal em MPa.", a, b, b, c)
	ex := fmt.Sprintf("Para um tensor de tensões bidimensional simétrico, as tensões principais são $(a+c)/2 \\pm \\sqrt{((a-c)/2)^2 + b^2}$, dando um máximo de %s MPa.", ans)
	return mkProblem(cid, "cons_principal_stress_max", kp, q, ans, ex, meta("MPa", "M L^-1 T^-2", "tração positiva", "plano de tensões principais bidimensional", "tensor de tensões de Cauchy simétrico", "b = 0 dá a maior tensão diagonal"), map[string]string{
		"sxx_MPa": strconv.Itoa(a),
		"sxy_MPa": strconv.Itoa(b),
		"syy_MPa": strconv.Itoa(c),
	})
}

func genPrincipalStressKP2(cid string, kp int) generator.Problem {
	// Second invariant I2 = a c - b^2.
	a := limit(-100, 300)
	b := limit(-100, 100)
	c := limit(-100, 300)
	i2 := float64(a*c) - float64(b*b)
	ans := fmt2(i2)
	q := fmt.Sprintf("Um estado de tensão plana tem $\\sigma_{xx} = %d$ MPa, $\\sigma_{yy} = %d$ MPa e $\\sigma_{xy} = %d$ MPa. Calcule o segundo invariante principal $I_2 = \\det\\sigma = \\sigma_{xx}\\sigma_{yy} - \\sigma_{xy}^2$ em MPa².", a, c, b)
	ex := fmt.Sprintf("O determinante do tensor de tensões bidimensional é $I_2 = (%d)(%d) - (%d)^2 = %s$ MPa².", a, c, b, ans)
	return mkProblem(cid, "cons_principal_stress_invariant", kp, q, ans, ex, meta("MPa²", "M² L^-2 T^-4", "invariante com sinal", "tensor de tensões bidimensional", "tensor de tensões de Cauchy simétrico", "b = 0 dá o produto das tensões normais"), map[string]string{
		"sxx_MPa": strconv.Itoa(a),
		"sxy_MPa": strconv.Itoa(b),
		"syy_MPa": strconv.Itoa(c),
	})
}

func genPrincipalStressKP3(cid string, kp int) generator.Problem {
	// Maximum in-plane shear stress.
	a := limit(-100, 300)
	b := limit(-100, 100)
	c := limit(-100, 300)
	tmax := math.Hypot(float64(a-c)/2.0, float64(b))
	ans := fmt2(tmax)
	q := fmt.Sprintf("Um estado de tensão plana é $\\sigma = [[%d, %d], [%d, %d]]$ em MPa. Calcule a tensão de cisalhamento máxima no plano em MPa.", a, b, b, c)
	ex := fmt.Sprintf("A tensão de cisalhamento máxima no plano é metade da diferença das tensões principais: $\\tau_{max} = \\sqrt{((a-c)/2)^2 + b^2} = %s$ MPa.", ans)
	return mkProblem(cid, "cons_principal_max_shear", kp, q, ans, ex, meta("MPa", "M L^-1 T^-2", "módulo da tensão de cisalhamento", "círculo de Mohr para tensão plana", "tensor de tensões de Cauchy simétrico", "tensão hidrostática a = c, b = 0 dá cisalhamento nulo"), map[string]string{
		"sxx_MPa": strconv.Itoa(a),
		"sxy_MPa": strconv.Itoa(b),
		"syy_MPa": strconv.Itoa(c),
	})
}

// 17. fluids.cons.hydrostatics

func genHydrostaticsKP1(cid string, kp int) generator.Problem {
	// Hydrostatic pressure p = p0 + rho g h.
	p0KPa := limit(80, 120)
	rho := limit(600, 1300)
	hTenth := limit(1, 500)
	h := float64(hTenth) / 10.0
	p := float64(p0KPa) + float64(rho)*gravity*h/1000.0
	ans := fmt2(p)
	q := fmt.Sprintf("Um líquido de densidade %d kg/m³ está sob uma pressão de superfície de %d kPa. Usando $g = 9.81$ m/s², calcule a pressão hidrostática absoluta em kPa a uma profundidade de %s m.", rho, p0KPa, fmt2(h))
	ex := fmt.Sprintf("O equilíbrio hidrostático fornece $p = p_0 + \\rho g h = %d + %d \\times 9.81 \\times %s / 1000 = %s$ kPa.", p0KPa, rho, fmt2(h), ans)
	return mkProblem(cid, "cons_hydrostatic_pressure_depth", kp, q, ans, ex, meta("kPa", "M L^-1 T^-2", "pressão absoluta positiva", "coordenada vertical de profundidade h", "fluido estático incompressível com densidade constante", "h = 0 fornece a pressão na superfície"), map[string]string{
		"p0_kPa":   strconv.Itoa(p0KPa),
		"rho_kgm3": strconv.Itoa(rho),
		"h_m":      fmt2(h),
	})
}

func genHydrostaticsKP2(cid string, kp int) generator.Problem {
	// Buoyant force on submerged block fraction.
	lCm := limit(5, 100)
	wCm := limit(5, 100)
	hCm := limit(5, 100)
	sHund := limit(10, 95)
	rho := limit(600, 1300)
	s := float64(sHund) / 100.0
	vol := float64(lCm) * float64(wCm) * float64(hCm) * 1e-6 * s
	fb := float64(rho) * gravity * vol
	ans := fmt2(fb)
	q := fmt.Sprintf("Um bloco retangular medindo %d cm por %d cm por %d cm está %s por cento submerso em um fluido de densidade %d kg/m³. Usando $g = 9.81$ m/s², calcule a força de empuxo em N.", lCm, wCm, hCm, fmt2(s*100.0), rho)
	ex := fmt.Sprintf("O volume deslocado é $lwh \\times s = %s$ m³, então $F_b = \\rho g V_{sub} = %s$ N.", fmt3(vol), ans)
	return mkProblem(cid, "cons_hydrostatic_buoyancy", kp, q, ans, ex, meta("N", "M L T^-2", "empuxo positivo para cima", "gravidade vertical com bloco submerso", "empuxo de Arquimedes em fluido estático de densidade constante", "fração totalmente submersa 1 fornece volume deslocado total"), map[string]string{
		"l_cm":     strconv.Itoa(lCm),
		"w_cm":     strconv.Itoa(wCm),
		"h_cm":     strconv.Itoa(hCm),
		"sub_pct":  fmt2(s * 100.0),
		"rho_kgm3": strconv.Itoa(rho),
	})
}

func genHydrostaticsKP3(cid string, kp int) generator.Problem {
	// Floating prism submerged depth: h_sub = h rho_b / rho_f.
	hCm := limit(5, 100)
	rhoB := limit(300, 1000)
	rhoF := rhoB + limit(50, 400)
	hSub := float64(hCm) * float64(rhoB) / float64(rhoF)
	ans := fmt2(hSub)
	q := fmt.Sprintf("Um prisma sólido de altura %d cm e densidade %d kg/m³ flutua na vertical em um líquido de densidade %d kg/m³. Calcule sua profundidade submersa em cm.", hCm, rhoB, rhoF)
	ex := fmt.Sprintf("O equilíbrio de flutuação fornece $h_{sub} = h\\,\\rho_b/\\rho_f = %d \\times %d/%d = %s$ cm.", hCm, rhoB, rhoF, ans)
	return mkProblem(cid, "cons_hydrostatic_floating_depth", kp, q, ans, ex, meta("cm", "L", "profundidade submersa positiva", "prisma flutuante vertical", "corpo flutuante estático com densidade do corpo menor que a densidade do fluido", "densidade do corpo se aproximando da densidade do fluido fornece submersão total"), map[string]string{
		"h_cm":  strconv.Itoa(hCm),
		"rho_b": strconv.Itoa(rhoB),
		"rho_f": strconv.Itoa(rhoF),
	})
}

// 18. fluids.cons.energy_balance

func genEnergyBalanceKP1(cid string, kp int) generator.Problem {
	// Simple shear viscous dissipation per volume Phi = mu gamma^2.
	muMPas := limit(1, 500)
	gamma := limit(1, 500)
	phi := (float64(muMPas) * 1e-3) * float64(gamma) * float64(gamma)
	ans := fmt2(phi)
	q := fmt.Sprintf("Um fluido newtoniano com viscosidade dinâmica %d mPa s sofre cisalhamento simples a uma taxa de cisalhamento constante de %d 1/s. Calcule a taxa de dissipação viscosa volumétrica em W/m³.", muMPas, gamma)
	ex := fmt.Sprintf("No cisalhamento simples a função de dissipação é $\\Phi = \\mu \\dot\\gamma^2 = (%d\\times 10^{-3})(%d)^2 = %s$ W/m³.", muMPas, gamma, ans)
	return mkProblem(cid, "cons_energy_shear_dissipation", kp, q, ans, ex, meta("W/m³", "M L^-1 T^-3", "dissipação positiva aquecendo o fluido", "cisalhamento simples com velocidade ao longo de x variando em y", "fluido newtoniano incompressível com viscosidade constante", "taxa de cisalhamento nula fornece dissipação nula"), map[string]string{
		"mu_mPas":    strconv.Itoa(muMPas),
		"gamma_invs": strconv.Itoa(gamma),
	})
}

func genEnergyBalanceKP2(cid string, kp int) generator.Problem {
	// Hydraulic power required: P = rho g Q H / eta.
	rho := limit(600, 1300)
	qLs := limit(1, 500)
	hM := limit(1, 100)
	etaPct := limit(50, 95)
	q := float64(qLs) / 1000.0
	eta := float64(etaPct) / 100.0
	power := float64(rho) * gravity * q * float64(hM) / eta
	ans := fmt2(power)
	question := fmt.Sprintf("Uma bomba movendo %d L/s de líquido com densidade %d kg/m³ contra uma altura manométrica de %d m tem eficiência de %d por cento. Usando $g = 9.81$ m/s², calcule a potência de eixo fornecida em W.", qLs, rho, hM, etaPct)
	ex := fmt.Sprintf("A potência hidráulica útil é $\\rho g Q H$, então a potência de eixo fornecida é $P = \\rho g Q H/\\eta = %s$ W.", ans)
	return mkProblem(cid, "cons_energy_pump_power", kp, question, ans, ex, meta("W", "M L² T^-3", "potência positiva fornecida ao fluido", "bomba vertical com altura de entrada e saída", "bomba de líquido incompressível em regime permanente com eficiência constante", "eta = 1 fornece potência hidráulica ideal"), map[string]string{
		"rho_kgm3": strconv.Itoa(rho),
		"Q_Ls":     strconv.Itoa(qLs),
		"H_m":      strconv.Itoa(hM),
		"eta_pct":  strconv.Itoa(etaPct),
	})
}

func genEnergyBalanceKP3(cid string, kp int) generator.Problem {
	// Poiseuille dissipation per unit length: Q G = pi R^4 G^2 /(8 mu).
	rMm := limit(1, 100)
	gPam := limit(10, 10000)
	muMPas := limit(1, 500)
	R := float64(rMm) * 1e-3
	G := float64(gPam)
	mu := float64(muMPas) * 1e-3
	dissMWperM := math.Pi * math.Pow(R, 4) * G * G / (8.0 * mu) * 1000.0
	ans := fmt2(dissMWperM)
	q := fmt.Sprintf("Um tubo de raio %d mm transporta um líquido newtoniano de viscosidade %d mPa s impulsionado por um gradiente de pressão de %d Pa/m. Calcule a taxa de dissipação viscosa por unidade de comprimento do tubo em mW/m.", rMm, muMPas, gPam)
	ex := fmt.Sprintf("Para o escoamento de Hagen-Poiseuille $Q = \\pi R^4 G/(8\\mu)$, então a dissipação por comprimento é $Q G = \\pi R^4 G^2/(8\\mu) = %s$ mW/m.", ans)
	return mkProblem(cid, "cons_energy_poiseuille_dissipation", kp, q, ans, ex, meta("mW/m", "M L T^-3", "dissipação positiva por unidade de comprimento", "coordenada radial r do tubo com simetria axial", "escoamento laminar newtoniano em tubo completamente desenvolvido", "G -> 0 resulta em dissipação nula"), map[string]string{
		"R_mm":    strconv.Itoa(rMm),
		"G_Pam":   strconv.Itoa(gPam),
		"mu_mPas": strconv.Itoa(muMPas),
	})
}

// 19. fluids.cons.constitutive_objectivity

func genObjectivityKP1(cid string, kp int) generator.Problem {
	// Newtonian shear stress tau_xy = mu (du/dy + dv/dx).
	muMPas := limit(1, 500)
	bInv := limit(-100, 100)
	cInv := limit(-100, 100)
	tau := float64(muMPas) * 1e-3 * float64(bInv+cInv)
	ans := fmt3(tau)
	q := fmt.Sprintf("Um fluido newtoniano tem viscosidade dinâmica de %d mPa s. Em um ponto, os gradientes de velocidade são $\\partial u/\\partial y = %d$ 1/s e $\\partial v/\\partial x = %d$ 1/s. Calcule a tensão de cisalhamento $\\tau_{xy} = \\mu(\\partial u/\\partial y + \\partial v/\\partial x)$ em Pa.", muMPas, bInv, cInv)
	ex := fmt.Sprintf("A lei newtoniana objetiva usa o gradiente de velocidade simétrico, resultando em $\\tau_{xy} = \\mu(%d + %d) = %s$ Pa.", bInv, cInv, ans)
	return mkProblem(cid, "cons_objectivity_newtonian_shear", kp, q, ans, ex, meta("Pa", "M L^-1 T^-2", "componente de tensão de cisalhamento com sinal", "ponto cartesiano bidimensional", "fluido newtoniano isotrópico com viscosidade constante", "rotação de corpo rígido b = -c resulta em tensão nula"), map[string]string{
		"mu_mPas":    strconv.Itoa(muMPas),
		"du_dy_invs": strconv.Itoa(bInv),
		"dv_dx_invs": strconv.Itoa(cInv),
	})
}

func genObjectivityKP2(cid string, kp int) generator.Problem {
	// Scalar invariant norm of symmetric rate of strain D=[[a,b],[b,c]].
	aHund := limit(1, 200)
	bHund := limit(1, 200)
	cHund := limit(1, 200)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	c := float64(cHund) / 100.0
	norm := math.Sqrt(a*a + c*c + 2*b*b)
	ans := fmt3(norm)
	q := fmt.Sprintf("Um modelo constitutivo indiferente ao referencial depende da norma da taxa de deformação $\\sqrt{D:D}$ para $D = [[%s, %s], [%s, %s]]$ simétrico em 1/s. Calcule este invariante escalar em 1/s.", fmt2(a), fmt2(b), fmt2(b), fmt2(c))
	ex := fmt.Sprintf("Para um tensor simétrico $D:D = a^2 + c^2 + 2b^2$, então a norma é %s 1/s.", ans)
	return mkProblem(cid, "cons_objectivity_strain_norm", kp, q, ans, ex, meta("s^-1", "T^-1", "magnitude invariante não negativa", "espaço de tensores simétricos bidimensionais", "invariante escalar objetivo sob rotações rígidas", "tensor nulo resulta em norma nula"), map[string]string{
		"a_inv_s": fmt2(a),
		"b_inv_s": fmt2(b),
		"c_inv_s": fmt2(c),
	})
}

func genObjectivityKP3(cid string, kp int) generator.Problem {
	// Oldroyd-B first normal stress difference N1 = 2 mu lambda gamma^2.
	muMPas := limit(10, 500)
	lambdaHund := limit(1, 100)
	gamma := limit(1, 100)
	mu := float64(muMPas) * 1e-3
	lam := float64(lambdaHund) / 100.0
	n1 := 2.0 * mu * lam * float64(gamma) * float64(gamma)
	ans := fmt3(n1)
	q := fmt.Sprintf("Um fluido Oldroyd-B tem viscosidade de %d mPa s e tempo de relaxação de %s s sob cisalhamento estacionário a %d 1/s. Calcule a primeira diferença de tensões normais $N_1 = 2\\mu\\lambda\\dot\\gamma^2$ em Pa.", muMPas, fmt2(lam), gamma)
	ex := fmt.Sprintf("A derivada convectada superior gera tensão normal por estiramento, resultando em $N_1 = 2\\mu\\lambda\\dot\\gamma^2 = %s$ Pa.", ans)
	return mkProblem(cid, "cons_objectivity_normal_stress", kp, q, ans, ex, meta("Pa", "M L^-1 T^-2", "diferença de tensões normais positiva", "escoamento de cisalhamento simples com derivada convectada superior objetiva", "fluido Oldroyd-B em cisalhamento estacionário", "taxa de cisalhamento nula resulta em tensão normal nula"), map[string]string{
		"mu_mPas":    strconv.Itoa(muMPas),
		"lambda_s":   fmt2(lam),
		"gamma_invs": strconv.Itoa(gamma),
	})
}

// 20. fluids.cons.surface_tension

func genSurfaceTensionKP1(cid string, kp int) generator.Problem {
	// Young-Laplace spherical droplet: delta p = 2 gamma / R.
	gamma := limit(10, 90)
	rHund := limit(20, 5000)
	Rmm := float64(rHund) / 100.0
	dp := 2.0 * float64(gamma) / Rmm
	ans := fmt2(dp)
	q := fmt.Sprintf("Uma gota esférica de líquido tem raio de %s mm e tensão superficial de %d mN/m. Calcule o salto de pressão de Young-Laplace através de sua interface em Pa.", fmt2(Rmm), gamma)
	ex := fmt.Sprintf("Para uma interface curva $\\Delta p = 2\\gamma/R = 2(%d\\times 10^{-3})/(%s\\times 10^{-3}) = %s$ Pa.", gamma, fmt2(Rmm), ans)
	return mkProblem(cid, "cons_surface_tension_droplet", kp, q, ans, ex, meta("Pa", "M L^-1 T^-2", "pressão maior dentro da gota", "interface esférica com normal externa", "gota esférica estática com tensão superficial constante", "R -> infinito resulta em salto de pressão nulo"), map[string]string{
		"gamma_mNm": strconv.Itoa(gamma),
		"R_mm":      fmt2(Rmm),
	})
}

func genSurfaceTensionKP2(cid string, kp int) generator.Problem {
	// Capillary rise h = 2 gamma cos(theta)/(rho g r).
	gamma := limit(10, 90)
	thetaDeg := limit(0, 80)
	rho := limit(700, 1300)
	rHund := limit(50, 500)
	rMm := float64(rHund) / 100.0
	th := float64(thetaDeg) * math.Pi / 180.0
	hM := 2.0 * (float64(gamma) * 1e-3) * math.Cos(th) / (float64(rho) * gravity * (rMm * 1e-3))
	ans := fmt2(hM * 1000.0)
	q := fmt.Sprintf("Um tubo de vidro de raio %s mm está imerso em um líquido de densidade %d kg/m³ e tensão superficial %d mN/m. O ângulo de contato é %d graus. Usando $g = 9.81$ m/s², calcule a ascensão capilar em mm.", fmt2(rMm), rho, gamma, thetaDeg)
	ex := fmt.Sprintf("A ascensão capilar é $h = 2\\gamma\\cos\\theta/(\\rho g r)$, o que resulta em %s mm.", ans)
	return mkProblem(cid, "cons_surface_tension_capillary", kp, q, ans, ex, meta("mm", "L", "ascensão positiva para theta < 90 graus", "tubo capilar vertical", "líquido molhante com ângulo de contato e densidade constantes", "theta = 90 graus resulta em ascensão nula"), map[string]string{
		"gamma_mNm": strconv.Itoa(gamma),
		"theta_deg": strconv.Itoa(thetaDeg),
		"rho_kgm3":  strconv.Itoa(rho),
		"r_mm":      fmt2(rMm),
	})
}

func genSurfaceTensionKP3(cid string, kp int) generator.Problem {
	// Soap bubble with two interfaces: delta p = 4 gamma / R.
	gamma := limit(10, 90)
	rHund := limit(20, 5000)
	Rmm := float64(rHund) / 100.0
	dp := 4.0 * float64(gamma) / Rmm
	ans := fmt2(dp)
	q := fmt.Sprintf("Uma bolha de sabão esférica no ar tem raio de %s mm e tensão superficial de %d mN/m. Calcule a pressão em excesso dentro da bolha em Pa.", fmt2(Rmm), gamma)
	ex := fmt.Sprintf("Um filme de sabão tem duas superfícies, então $\\Delta p = 4\\gamma/R = 4(%d\\times 10^{-3})/(%s\\times 10^{-3}) = %s$ Pa.", gamma, fmt2(Rmm), ans)
	return mkProblem(cid, "cons_surface_tension_soap_bubble", kp, q, ans, ex, meta("Pa", "M L^-1 T^-2", "pressão maior dentro da bolha", "filme de sabão esférico com superfície interna e externa", "bolha esférica com duas interfaces iguais", "R -> infinito dá pressão em excesso nula"), map[string]string{
		"gamma_mNm": strconv.Itoa(gamma),
		"R_mm":      fmt2(Rmm),
	})
}
