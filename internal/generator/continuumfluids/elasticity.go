package continuumfluids

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

// 21. fluids.elas.hookes_law

func genHookeKP1(cid string, kp int) generator.Problem {
	// Uniaxial Hooke's law sigma = E * dL / L.
	eGPa := limit(50, 210)
	lMm := limit(100, 1000)
	dlUm := limit(1, 500)
	sigma := float64(eGPa) * float64(dlUm) / float64(lMm)
	ans := fmt2(sigma)
	q := fmt.Sprintf("Uma barra de aço com módulo de Young de %d GPa e comprimento original de %d mm alonga-se em %d micrômetros sob carga axial. Calcule a tensão axial em MPa.", eGPa, lMm, dlUm)
	ex := fmt.Sprintf("A deformação axial é $\\varepsilon = \\Delta L/L = (%d\\times 10^{-6})/(%d\\times 10^{-3})$, então $\\sigma = E\\varepsilon = %s$ MPa.", dlUm, lMm, ans)
	return mkProblem(cid, "elas_hooke_uniaxial_stress", kp, q, ans, ex, meta("MPa", "M L^-1 T^-2", "tensão de tração positiva", "coordenada unidimensional da barra axial", "elasticidade linear isotrópica de pequenas deformações em tração uniaxial", "delta L = 0 dá tensão nula"), map[string]string{
		"E_GPa": strconv.Itoa(eGPa),
		"L_mm":  strconv.Itoa(lMm),
		"dL_um": strconv.Itoa(dlUm),
	})
}

func genHookeKP2(cid string, kp int) generator.Problem {
	// Shear Hooke's law tau = G gamma with G = E/(2(1+nu)).
	eGPa := limit(20, 210)
	nuHund := limit(10, 45)
	gammaMilli := limit(1, 100)
	nu := float64(nuHund) / 100.0
	gamma := float64(gammaMilli) / 1000.0
	GMPa := float64(eGPa) * 1000.0 / (2.0 * (1.0 + nu))
	tau := GMPa * gamma
	ans := fmt3(tau)
	q := fmt.Sprintf("Um sólido elástico isotrópico tem módulo de Young de %d GPa e coeficiente de Poisson de %s. Ele suporta uma deformação de cisalhamento de %s. Calcule a tensão de cisalhamento em MPa.", eGPa, fmt2(nu), fmt3(gamma))
	ex := fmt.Sprintf("O módulo de cisalhamento é $G = E/[2(1+\\nu)] = %s$ MPa, então $\\tau = G\\gamma = %s$ MPa.", fmt2(GMPa), ans)
	return mkProblem(cid, "elas_hooke_shear_stress", kp, q, ans, ex, meta("MPa", "M L^-1 T^-2", "tensão de cisalhamento com sinal", "ponto material isotrópico", "elasticidade linear isotrópica de pequenas deformações", "gama = 0 dá tensão de cisalhamento nula"), map[string]string{
		"E_GPa":        strconv.Itoa(eGPa),
		"nu":           fmt2(nu),
		"shear_strain": fmt3(gamma),
	})
}

func genHookeKP3(cid string, kp int) generator.Problem {
	// Bulk compression: delta V (mL) = V0 (L) * p (MPa) / K (GPa).
	v0L := limit(1, 500)
	pMPa := limit(1, 100)
	kGPa := limit(50, 300)
	dv := float64(v0L) * float64(pMPa) / float64(kGPa)
	ans := fmt3(dv)
	q := fmt.Sprintf("Um volume de líquido de %d L é comprimido por uma pressão em excesso de %d MPa. Seu módulo de compressibilidade é %d GPa. Calcule o módulo da diminuição de volume em mL.", v0L, pMPa, kGPa)
	ex := fmt.Sprintf("O módulo da deformação volumétrica é $\\Delta V/V = p/K$, então $\\Delta V = %d \\times (%d\\times 10^6)/(%d\\times 10^9) = %s$ mL.", v0L, pMPa, kGPa, ans)
	return mkProblem(cid, "elas_hooke_bulk_compression", kp, q, ans, ex, meta("mL", "L³", "módulo da compressão positivo", "compressão hidrostática de um volume", "resposta volumétrica elástica linear em pequena deformação volumétrica", "p = 0 dá variação de volume nula"), map[string]string{
		"V0_L":  strconv.Itoa(v0L),
		"p_MPa": strconv.Itoa(pMPa),
		"K_GPa": strconv.Itoa(kGPa),
	})
}

// 22. fluids.elas.lame_moduli

func genLameKP1(cid string, kp int) generator.Problem {
	// Lame first parameter lambda = E nu / ((1+nu)(1-2nu)).
	eGPa := limit(10, 300)
	nuHund := limit(10, 45)
	nu := float64(nuHund) / 100.0
	lambda := float64(eGPa) * nu / ((1.0 + nu) * (1.0 - 2.0*nu))
	ans := fmt3(lambda)
	q := fmt.Sprintf("Um material elástico linear isotrópico tem módulo de Young de %d GPa e coeficiente de Poisson de %s. Calcule o primeiro parâmetro de Lamé $\\lambda$ em GPa.", eGPa, fmt2(nu))
	ex := fmt.Sprintf("Usando $\\lambda = E\\nu/[(1+\\nu)(1-2\\nu)]$ obtém-se $\\lambda = %s$ GPa.", ans)
	return mkProblem(cid, "elas_lame_lambda", kp, q, ans, ex, meta("GPa", "M L^-1 T^-2", "positivo para nu entre 0 e 0,5", "ponto material isotrópico", "elasticidade linear isotrópica com -1 < nu < 0,5", "nu -> 0 dá lambda -> 0"), map[string]string{
		"E_GPa": strconv.Itoa(eGPa),
		"nu":    fmt2(nu),
	})
}

func genLameKP2(cid string, kp int) generator.Problem {
	// Young's modulus from Lame constants: E = mu (3 lambda + 2 mu)/(lambda + mu).
	lambda := limit(1, 300)
	mu := limit(1, 300)
	eVal := float64(mu) * (3.0*float64(lambda) + 2.0*float64(mu)) / (float64(lambda) + float64(mu))
	ans := fmt3(eVal)
	q := fmt.Sprintf("Um sólido isotrópico tem parâmetros de Lamé $\\lambda = %d$ GPa e $\\mu = %d$ GPa. Calcule o módulo de Young $E = \\mu(3\\lambda + 2\\mu)/(\\lambda + \\mu)$ em GPa.", lambda, mu)
	ex := fmt.Sprintf("Substituindo os parâmetros de Lamé obtém-se $E = %s$ GPa.", ans)
	return mkProblem(cid, "elas_lame_young_from_lame", kp, q, ans, ex, meta("GPa", "M L^-1 T^-2", "módulo de Young positivo", "ponto material isotrópico", "elasticidade linear isotrópica com parâmetros de Lamé positivos", "lambda -> 0 dá E -> 3 mu"), map[string]string{
		"lambda_GPa": strconv.Itoa(lambda),
		"mu_GPa":     strconv.Itoa(mu),
	})
}

func genLameKP3(cid string, kp int) generator.Problem {
	// Bulk modulus K = E / (3 (1 - 2 nu)).
	eGPa := limit(10, 300)
	nuHund := limit(10, 45)
	nu := float64(nuHund) / 100.0
	kVal := float64(eGPa) / (3.0 * (1.0 - 2.0*nu))
	ans := fmt3(kVal)
	q := fmt.Sprintf("Um sólido elástico linear tem módulo de Young de %d GPa e coeficiente de Poisson de %s. Calcule seu módulo de compressibilidade $K = E/[3(1-2\\nu)]$ em GPa.", eGPa, fmt2(nu))
	ex := fmt.Sprintf("Calculando $K = E/[3(1-2\\nu)]$ obtém-se %s GPa.", ans)
	return mkProblem(cid, "elas_lame_bulk_modulus", kp, q, ans, ex, meta("GPa", "M L^-1 T^-2", "módulo de compressibilidade positivo", "ponto material hidrostático", "elasticidade linear isotrópica com nu < 0,5", "nu -> 0,5 dá K -> infinito no limite incompressível"), map[string]string{
		"E_GPa": strconv.Itoa(eGPa),
		"nu":    fmt2(nu),
	})
}

// 23. fluids.elas.navier_cauchy

func genNavierCauchyKP1(cid string, kp int) generator.Problem {
	// Body force magnitude for static Navier-Cauchy equilibrium with u=(a x^2, b y^2).
	lambda := limit(10, 200)
	mu := limit(10, 200)
	aHund := limit(1, 100)
	bHund := limit(1, 100)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	force := 2.0 * (float64(lambda) + 2.0*float64(mu)) * math.Hypot(a, b)
	ans := fmt3(force)
	q := fmt.Sprintf("Um sólido elástico isotrópico estático tem $\\lambda = %d$ GPa e $\\mu = %d$ GPa. Seu campo de deslocamento é $u_x = %s x^2$ e $u_y = %s y^2$ com x e y em m. Calcule o módulo da força de corpo por unidade de volume necessária em GN/m³ a partir das equações de Navier-Cauchy.", lambda, mu, fmt2(a), fmt2(b))
	ex := fmt.Sprintf("O equilíbrio estático exige $\\mathbf{f} = -(\\lambda+\\mu)\\nabla(\\nabla\\cdot\\mathbf{u}) - \\mu\\nabla^2\\mathbf{u}$, cujo módulo aqui é $2(\\lambda+2\\mu)\\sqrt{a^2+b^2} = %s$ GN/m³.", ans)
	return mkProblem(cid, "elas_navier_cauchy_quadratic_force", kp, q, ans, ex, meta("GN/m³", "M L^-2 T^-2", "módulo positivo da força de corpo", "campo de deslocamento cartesiano bidimensional", "elasticidade linear isotrópica homogênea estática", "gradientes de deslocamento nulos dão força de corpo nula"), map[string]string{
		"lambda_GPa": strconv.Itoa(lambda),
		"mu_GPa":     strconv.Itoa(mu),
		"a_inv_m":    fmt2(a),
		"b_inv_m":    fmt2(b),
	})
}

func genNavierCauchyKP2(cid string, kp int) generator.Problem {
	// Body force y-component for displacement u=(a x y, b x^2).
	lambda := limit(10, 200)
	mu := limit(10, 200)
	aHund := limit(1, 100)
	bHund := limit(1, 100)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	fy := -((float64(lambda)+float64(mu))*a + 2.0*float64(mu)*b)
	ans := fmt3(fy)
	q := fmt.Sprintf("Um sólido elástico estático tem $\\lambda = %d$ GPa e $\\mu = %d$ GPa. Seu campo de deslocamento é $u_x = %s x y$ e $u_y = %s x^2$ com x e y em m. Calcule a componente y da força de corpo por unidade de volume necessária em GN/m³ a partir do equilíbrio estático de Navier-Cauchy.", lambda, mu, fmt2(a), fmt2(b))
	ex := fmt.Sprintf("Avaliando $-(\\lambda+\\mu)\\partial_y(\\nabla\\cdot u) - \\mu\\nabla^2 u_y$ obtém-se $f_y = -[(\\lambda+\\mu)a + 2\\mu b] = %s$ GN/m³.", ans)
	return mkProblem(cid, "elas_navier_cauchy_cubic_force", kp, q, ans, ex, meta("GN/m³", "M L^-2 T^-2", "componente com sinal da força de corpo", "campo de deslocamento cartesiano bidimensional", "elasticidade linear isotrópica homogênea estática", "gradientes nulos dão força de corpo nula"), map[string]string{
		"lambda_GPa": strconv.Itoa(lambda),
		"mu_GPa":     strconv.Itoa(mu),
		"a_inv_m":    fmt2(a),
		"b_inv_m":    fmt2(b),
	})
}

func genNavierCauchyKP3(cid string, kp int) generator.Problem {
	// Uniaxial strain stress sigma = (lambda+2mu) epsilon.
	lambda := limit(1, 200)
	mu := limit(1, 200)
	epsMilli := limit(1, 50)
	eps := float64(epsMilli) / 1000.0
	sigmaMPa := (float64(lambda) + 2.0*float64(mu)) * 1000.0 * eps
	ans := fmt2(sigmaMPa)
	q := fmt.Sprintf("Um sólido elástico isotrópico com $\\lambda = %d$ GPa e $\\mu = %d$ GPa está restrito a uma deformação uniaxial de %s. Calcule a tensão axial em MPa a partir da relação constitutiva isotrópica de Navier-Cauchy.", lambda, mu, fmt3(eps))
	ex := fmt.Sprintf("Para deformação uniaxial com deformação lateral nula, a tensão axial é $\\sigma = (\\lambda + 2\\mu)\\varepsilon = %s$ MPa.", ans)
	return mkProblem(cid, "elas_navier_cauchy_uniaxial_stress", kp, q, ans, ex, meta("MPa", "M L^-1 T^-2", "tensão de tração positiva", "coluna unidimensional restringida", "elasticidade linear isotrópica com deslocamento lateral restringido", "epsilon = 0 dá tensão nula"), map[string]string{
		"lambda_GPa": strconv.Itoa(lambda),
		"mu_GPa":     strconv.Itoa(mu),
		"epsilon":    fmt3(eps),
	})
}

// 24. fluids.elas.compatibility

func genCompatibilityKP1(cid string, kp int) generator.Problem {
	// 2D Saint-Venant residual for eps_xx=a y^2, eps_yy=b x^2, eps_xy=c x y.
	aHund := limit(-100, 100)
	bHund := limit(-100, 100)
	cHund := limit(-100, 100)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	c := float64(cHund) / 100.0
	res := 2.0*a + 2.0*b - 2.0*c
	ans := fmt3(res)
	q := fmt.Sprintf("Um campo de deformação plano é $\\varepsilon_{xx} = %s y^2$, $\\varepsilon_{yy} = %s x^2$ e $\\varepsilon_{xy} = %s x y$ com x e y em m. Calcule o resíduo de compatibilidade de Saint-Venant $\\partial_{yy}\\varepsilon_{xx} + \\partial_{xx}\\varepsilon_{yy} - 2\\partial_{xy}\\varepsilon_{xy}$ em 1/m².", fmt2(a), fmt2(b), fmt2(c))
	ex := fmt.Sprintf("Derivando duas vezes obtém-se $2a + 2b - 2c = 2(%s) + 2(%s) - 2(%s) = %s$ 1/m².", fmt2(a), fmt2(b), fmt2(c), ans)
	return mkProblem(cid, "elas_compat_2d_residual", kp, q, ans, ex, meta("m^-2", "L^-2", "resíduo de compatibilidade com sinal", "campo de deformação cartesiano bidimensional", "teste de compatibilidade de campo de deformação infinitesimal suave", "resíduo nulo significa campo de deformação compatível"), map[string]string{
		"a_inv_m2": fmt2(a),
		"b_inv_m2": fmt2(b),
		"c_inv_m2": fmt2(c),
	})
}

func genCompatibilityKP2(cid string, kp int) generator.Problem {
	// Axisymmetric radial displacement u_r = a r + b/r, hoop strain = a + b/r^2.
	aHund := limit(1, 200)
	bHund := limit(1, 500)
	rTenth := limit(5, 500)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	r := float64(rTenth) / 10.0
	eps := a + b/(r*r)
	ans := fmt4(eps)
	q := fmt.Sprintf("Um campo de deslocamento axissimétrico é $u_r = %s r + %s/r$ com r em m e deslocamento radial em m. Calcule a deformação circunferencial $\\varepsilon_{\\theta\\theta} = u_r/r$ em r = %s m.", fmt2(a), fmt2(b), fmt2(r))
	ex := fmt.Sprintf("A deformação circunferencial é $\\varepsilon_{\\theta\\theta} = a + b/r^2 = %s + %s/%s^2 = %s$.", fmt2(a), fmt2(b), fmt2(r), ans)
	return mkProblem(cid, "elas_compat_axisymmetric_hoop", kp, q, ans, ex, meta("1", "dimensionless", "deformação circunferencial com sinal", "coordenadas cilíndricas axissimétricas", "deslocamento radial suave compatível com deslocamento unívoco", "r -> infinito dá deformação circunferencial a"), map[string]string{
		"a":    fmt2(a),
		"b_m2": fmt2(b),
		"r_m":  fmt2(r),
	})
}

func genCompatibilityKP3(cid string, kp int) generator.Problem {
	// Engineering shear from compatible displacement u_x=a x y^2, u_y=b x^2 y.
	aHund := limit(1, 100)
	bHund := limit(1, 100)
	xTenth := limit(5, 100)
	yTenth := limit(5, 100)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	x := float64(xTenth) / 10.0
	y := float64(yTenth) / 10.0
	gamma := 2.0 * x * y * (a + b)
	ans := fmt3(gamma)
	q := fmt.Sprintf("Um campo de deslocamento compatível é $u_x = %s x y^2$ e $u_y = %s x^2 y$ com x e y em m. Calcule a deformação de cisalhamento de engenharia $\\gamma_{xy} = \\partial_y u_x + \\partial_x u_y$ em x = %s m e y = %s m.", fmt2(a), fmt2(b), fmt2(x), fmt2(y))
	ex := fmt.Sprintf("Derivando o deslocamento obtém-se $\\gamma_{xy} = 2(a+b)xy = %s$.", ans)
	return mkProblem(cid, "elas_compat_displacement_shear", kp, q, ans, ex, meta("1", "dimensionless", "deformação de cisalhamento de engenharia com sinal", "campo de deslocamento cartesiano bidimensional", "campo de deslocamento compatível de pequenas deformações", "x = 0 ou y = 0 dá cisalhamento nulo"), map[string]string{
		"a_inv_m2": fmt2(a),
		"b_inv_m2": fmt2(b),
		"x_m":      fmt2(x),
		"y_m":      fmt2(y),
	})
}

// 25. fluids.elas.airy_stress

func genAiryKP1(cid string, kp int) generator.Problem {
	// Airy stress phi = a x^2 y + b x y^2: sigma_xy = -2(a x + b y).
	a := limit(1, 50)
	b := limit(1, 50)
	xTenth := limit(1, 50)
	yTenth := limit(1, 50)
	x := float64(xTenth) / 10.0
	y := float64(yTenth) / 10.0
	sxy := -2.0 * (float64(a)*x + float64(b)*y)
	ans := fmt2(sxy)
	q := fmt.Sprintf("Um campo de tensão plana é gerado pela função de Airy $\\phi = %d x^2 y + %d x y^2$ com x e y em m e coeficientes em N/m³. Calcule a tensão de cisalhamento $\\sigma_{xy} = -\\partial_{xy}\\phi$ em x = %s m e y = %s m em Pa.", a, b, fmt2(x), fmt2(y))
	ex := fmt.Sprintf("A diferenciação mista dá $\\sigma_{xy} = -(2a x + 2b y) = %s$ Pa.", ans)
	return mkProblem(cid, "elas_airy_shear_stress", kp, q, ans, ex, meta("Pa", "M L^-1 T^-2", "tensão de cisalhamento com sinal", "campo de tensões cartesiano bidimensional", "equilíbrio de tensão plana ou deformação plana sem força de corpo", "a = b = 0 resulta em tensão nula"), map[string]string{
		"a_Nm3": strconv.Itoa(a),
		"b_Nm3": strconv.Itoa(b),
		"x_m":   fmt2(x),
		"y_m":   fmt2(y),
	})
}

func genAiryKP2(cid string, kp int) generator.Problem {
	// Biharmonic residual for phi = a x^4 + b x^2 y^2 + c y^4: 24a + 8b + 24c.
	aHund := limit(-100, 100)
	bHund := limit(-100, 100)
	cHund := limit(-100, 100)
	a := float64(aHund) / 100.0
	b := float64(bHund) / 100.0
	c := float64(cHund) / 100.0
	res := 24.0*a + 8.0*b + 24.0*c
	ans := fmt2(res)
	q := fmt.Sprintf("Uma função de tensão de Airy tem forma polinomial $\\phi = %s x^4 + %s x^2 y^2 + %s y^4$ com x e y em m. Calcule seu resíduo biharmônico $\\nabla^4 \\phi$ em N/m⁴.", fmt2(a), fmt2(b), fmt2(c))
	ex := fmt.Sprintf("As derivadas quartas dão $\\partial_{xxxx}\\phi = 24a$, $\\partial_{xxyy}\\phi = 4b$ e $\\partial_{yyyy}\\phi = 24c$, então $\\nabla^4\\phi = 24a + 8b + 24c = %s$ N/m⁴.", ans)
	return mkProblem(cid, "elas_airy_biharmonic_residual", kp, q, ans, ex, meta("N/m⁴", "M L^-3 T^-2", "resíduo biharmônico com sinal", "plano cartesiano bidimensional", "função de tensão de Airy suave em equilíbrio", "resíduo biharmônico nulo fornece um campo de tensão plana compatível"), map[string]string{
		"a": fmt2(a),
		"b": fmt2(b),
		"c": fmt2(c),
	})
}

func genAiryKP3(cid string, kp int) generator.Problem {
	// Plane-strain effective modulus E' = E / (1 - nu^2).
	eGPa := limit(10, 300)
	nuHund := limit(10, 45)
	nu := float64(nuHund) / 100.0
	eEff := float64(eGPa) / (1.0 - nu*nu)
	ans := fmt3(eEff)
	q := fmt.Sprintf("Um sólido elástico tem módulo de Young %d GPa e coeficiente de Poisson %s. Calcule o módulo efetivo em deformação plana $E' = E/(1-\\nu^2)$ em GPa.", eGPa, fmt2(nu))
	ex := fmt.Sprintf("O módulo efetivo em deformação plana é $E/(1-\\nu^2) = %s$ GPa, maior que E porque a deformação fora do plano é suprimida.", ans)
	return mkProblem(cid, "elas_airy_plane_strain_modulus", kp, q, ans, ex, meta("GPa", "M L^-1 T^-2", "módulo efetivo positivo", "deformação plana com deformação fora do plano suprimida", "elasticidade linear isotrópica em deformação plana", "nu -> 0 resulta em E' -> E"), map[string]string{
		"E_GPa": strconv.Itoa(eGPa),
		"nu":    fmt2(nu),
	})
}

// 26. fluids.elas.euler_bernoulli_beam

func genBeamKP1(cid string, kp int) generator.Problem {
	// Cantilever tip deflection delta = P L^3 / (3 E I).
	pN := limit(10, 500)
	lTenth := limit(5, 50)
	eGPa := limit(50, 210)
	iCm4 := limit(1, 500)
	L := float64(lTenth) / 10.0
	deltaMm := (100.0 / 3.0) * float64(pN) * math.Pow(L, 3) / (float64(eGPa) * float64(iCm4))
	ans := fmt3(deltaMm)
	q := fmt.Sprintf("Uma viga em balanço de comprimento %s m tem módulo de Young %d GPa e momento de inércia de área %d cm⁴. Uma carga pontual de %d N atua em sua extremidade livre. Calcule a deflexão na extremidade em mm pela teoria de vigas de Euler-Bernoulli.", fmt2(L), eGPa, iCm4, pN)
	ex := fmt.Sprintf("Para uma viga em balanço com carga na extremidade, $\\delta = PL^3/(3EI) = %s$ mm.", ans)
	return mkProblem(cid, "elas_beam_cantilever_point", kp, q, ans, ex, meta("mm", "L", "deflexão positiva ao longo da carga", "eixo unidimensional da viga com pequena deflexão transversal", "viga esbelta de Euler-Bernoulli com elasticidade linear", "P -> 0 resulta em deflexão nula"), map[string]string{
		"P_N":   strconv.Itoa(pN),
		"L_m":   fmt2(L),
		"E_GPa": strconv.Itoa(eGPa),
		"I_cm4": strconv.Itoa(iCm4),
	})
}

func genBeamKP2(cid string, kp int) generator.Problem {
	// Simply supported beam under uniform load w: max bending stress sigma = 6M/(b h^2).
	wNm := limit(10, 1000)
	lTenth := limit(10, 100)
	bMm := limit(20, 200)
	hMm := limit(20, 300)
	L := float64(lTenth) / 10.0
	M := float64(wNm) * L * L / 8.0
	sigmaPa := 6.0 * M / ((float64(bMm) * 1e-3) * math.Pow(float64(hMm)*1e-3, 2))
	ans := fmt2(sigmaPa / 1e6)
	q := fmt.Sprintf("Uma viga retangular simplesmente apoiada de comprimento %s m suporta uma carga uniforme de %d N/m. Sua seção transversal tem %d mm de largura e %d mm de altura. Calcule a tensão de flexão máxima em MPa.", fmt2(L), wNm, bMm, hMm)
	ex := fmt.Sprintf("O momento máximo é $wL^2/8$, e para um retângulo $\\sigma = 6M/(bh^2) = %s$ MPa.", ans)
	return mkProblem(cid, "elas_beam_simply_supported_stress", kp, q, ans, ex, meta("MPa", "M L^-1 T^-2", "tensão de tração e compressão nas fibras extremas", "eixo da viga com carga uniforme transversal", "viga de Euler-Bernoulli com seção transversal retangular", "w -> 0 resulta em tensão nula"), map[string]string{
		"w_Nm": strconv.Itoa(wNm),
		"L_m":  fmt2(L),
		"b_mm": strconv.Itoa(bMm),
		"h_mm": strconv.Itoa(hMm),
	})
}

func genBeamKP3(cid string, kp int) generator.Problem {
	// Cantilever under uniform load: delta = w L^4/(8 E I).
	wNm := limit(10, 1000)
	lTenth := limit(5, 50)
	eGPa := limit(50, 210)
	iCm4 := limit(1, 500)
	L := float64(lTenth) / 10.0
	deltaMm := 12.5 * float64(wNm) * math.Pow(L, 4) / (float64(eGPa) * float64(iCm4))
	ans := fmt2(deltaMm)
	q := fmt.Sprintf("Uma viga em balanço de comprimento %s m suporta uma carga uniforme de %d N/m. Seu módulo de Young é %d GPa e seu momento de inércia de área é igual a %d cm⁴. Calcule a deflexão na extremidade livre em mm.", fmt2(L), wNm, eGPa, iCm4)
	ex := fmt.Sprintf("Para uma viga em balanço com carga uniforme, $\\delta = wL^4/(8EI) = %s$ mm.", ans)
	return mkProblem(cid, "elas_beam_cantilever_uniform", kp, q, ans, ex, meta("mm", "L", "deflexão positiva para baixo", "eixo unidimensional da viga com carga transversal distribuída", "viga esbelta de Euler-Bernoulli com carga uniforme", "w -> 0 resulta em deflexão nula"), map[string]string{
		"w_Nm":  strconv.Itoa(wNm),
		"L_m":   fmt2(L),
		"E_GPa": strconv.Itoa(eGPa),
		"I_cm4": strconv.Itoa(iCm4),
	})
}

// 27. fluids.elas.saint_venant_torsion

func genTorsionKP1(cid string, kp int) generator.Problem {
	// Maximum shear stress in a solid circular shaft: tau = 2T/(pi R^3).
	tNm := limit(10, 5000)
	rHund := limit(500, 5000)
	R := float64(rHund) / 100.0 * 1e-3
	tauMPa := 2.0 * float64(tNm) / (math.Pi * R * R * R) / 1e6
	ans := fmt2(tauMPa)
	q := fmt.Sprintf("Um eixo circular maciço de raio %s mm transmite um torque de %d N m. Calcule a tensão de cisalhamento máxima em MPa.", fmt2(float64(rHund)/100.0), tNm)
	ex := fmt.Sprintf("Com momento polar de inércia $J = \\pi R^4/2$, a tensão na fibra externa é $\\tau_{max} = T R/J = 2T/(\\pi R^3) = %s$ MPa.", ans)
	return mkProblem(cid, "elas_torsion_max_shear", kp, q, ans, ex, meta("MPa", "M L^-1 T^-2", "magnitude positiva do cisalhamento", "coordenada radial da seção transversal circular", "torção de Saint-Venant de um eixo elástico circular maciço", "R -> infinito dá tensão nula para torque fixo"), map[string]string{
		"T_Nm": strconv.Itoa(tNm),
		"R_mm": fmt2(float64(rHund) / 100.0),
	})
}

func genTorsionKP2(cid string, kp int) generator.Problem {
	// Angle of twist phi = T L / (G J), J = pi R^4/2.
	tNm := limit(10, 5000)
	lTenth := limit(1, 100)
	gGPa := limit(20, 200)
	rHund := limit(500, 5000)
	L := float64(lTenth) / 10.0
	R := float64(rHund) / 100.0 * 1e-3
	G := float64(gGPa) * 1e9
	J := math.Pi * math.Pow(R, 4) / 2.0
	phiDeg := float64(tNm) * L / (G * J) * 180.0 / math.Pi
	ans := fmt3(phiDeg)
	q := fmt.Sprintf("Um eixo circular maciço de comprimento %s m e raio %s mm tem módulo de cisalhamento %d GPa. Ele suporta um torque de %d N m. Calcule o ângulo de torção em graus.", fmt2(L), fmt2(float64(rHund)/100.0), gGPa, tNm)
	ex := fmt.Sprintf("A torção é $\\phi = T L/(GJ)$ com $J = \\pi R^4/2$, resultando em %s graus.", ans)
	return mkProblem(cid, "elas_torsion_twist_angle", kp, q, ans, ex, meta("deg", "1", "torção positiva no sentido do torque", "eixo do eixo com seção transversal circular", "eixo circular elástico linear em torção pura", "T -> 0 dá torção nula"), map[string]string{
		"T_Nm":  strconv.Itoa(tNm),
		"L_m":   fmt2(L),
		"G_GPa": strconv.Itoa(gGPa),
		"R_mm":  fmt2(float64(rHund) / 100.0),
	})
}

func genTorsionKP3(cid string, kp int) generator.Problem {
	// Torsional rigidity GJ = G pi R^4/2 in kN m^2.
	gGPa := limit(20, 200)
	rHund := limit(500, 5000)
	R := float64(rHund) / 100.0 * 1e-3
	GJ := float64(gGPa) * 1e9 * math.Pi * math.Pow(R, 4) / 2.0 / 1e3
	ans := fmt2(GJ)
	q := fmt.Sprintf("Um eixo circular de raio %s mm é feito de material com módulo de cisalhamento %d GPa. Calcule sua rigidez torcional $GJ$ em kN m² usando $J = \\pi R^4/2$.", fmt2(float64(rHund)/100.0), gGPa)
	ex := fmt.Sprintf("O segundo momento polar é $J = \\pi R^4/2$, então $GJ = %s$ kN m².", ans)
	return mkProblem(cid, "elas_torsion_rigidity", kp, q, ans, ex, meta("kN m²", "M L³ T^-2", "rigidez torcional positiva", "seção transversal do eixo circular", "torção de Saint-Venant com função de tensão de Prandtl", "R -> 0 dá rigidez nula"), map[string]string{
		"G_GPa": strconv.Itoa(gGPa),
		"R_mm":  fmt2(float64(rHund) / 100.0),
	})
}

// 28. fluids.elas.strain_energy

func genStrainEnergyKP1(cid string, kp int) generator.Problem {
	// Uniaxial strain energy density u = sigma^2/(2E).
	sigmaMPa := limit(10, 1000)
	eGPa := limit(20, 300)
	uKJm3 := float64(sigmaMPa*sigmaMPa) / (2.0 * float64(eGPa))
	ans := fmt2(uKJm3)
	q := fmt.Sprintf("Um material elástico com módulo de Young %d GPa é carregado com uma tensão axial de %d MPa. Calcule a densidade de energia de deformação elástica uniaxial $u = \\sigma^2/(2E)$ em kJ/m³.", eGPa, sigmaMPa)
	ex := fmt.Sprintf("A densidade de energia de deformação é $u = (%d\\times 10^6)^2/[2(%d\\times 10^9)] = %s$ kJ/m³.", sigmaMPa, eGPa, ans)
	return mkProblem(cid, "elas_energy_uniaxial_density", kp, q, ans, ex, meta("kJ/m³", "M L^-1 T^-2", "densidade de energia armazenada não negativa", "estado de tensão uniaxial", "material elástico linear abaixo do escoamento", "sigma = 0 dá energia armazenada nula"), map[string]string{
		"sigma_MPa": strconv.Itoa(sigmaMPa),
		"E_GPa":     strconv.Itoa(eGPa),
	})
}

func genStrainEnergyKP2(cid string, kp int) generator.Problem {
	// Axial strain energy U = P^2 L/(2 E A).
	pKN := limit(1, 500)
	lTenth := limit(1, 100)
	eGPa := limit(20, 210)
	aCm2 := limit(1, 200)
	L := float64(lTenth) / 10.0
	U := 5.0 * float64(pKN*pKN) * L / (float64(eGPa) * float64(aCm2))
	ans := fmt3(U)
	q := fmt.Sprintf("Uma barra de comprimento %s m tem módulo de Young %d GPa e área da seção transversal %d cm². Ela suporta uma força axial de tração de %d kN. Calcule sua energia de deformação elástica em J.", fmt2(L), eGPa, aCm2, pKN)
	ex := fmt.Sprintf("Para uma barra axial uniforme $U = P^2 L/(2EA) = %s$ J.", ans)
	return mkProblem(cid, "elas_energy_axial_bar", kp, q, ans, ex, meta("J", "M L² T^-2", "energia armazenada não negativa", "barra axial unidimensional", "barra elástica linear com força axial uniforme", "P = 0 dá energia nula"), map[string]string{
		"P_kN":  strconv.Itoa(pKN),
		"L_m":   fmt2(L),
		"E_GPa": strconv.Itoa(eGPa),
		"A_cm2": strconv.Itoa(aCm2),
	})
}

func genStrainEnergyKP3(cid string, kp int) generator.Problem {
	// Maxwell-Betti cross deflection delta(a) = P a^2 (3L-a)/(6EI).
	pN := limit(10, 500)
	lTenth := limit(5, 50)
	aTenth := limit(1, lTenth)
	eGPa := limit(50, 210)
	iCm4 := limit(1, 500)
	L := float64(lTenth) / 10.0
	a := float64(aTenth) / 10.0
	deltaMm := (50.0 / 3.0) * float64(pN) * a * a * (3.0*L - a) / (float64(eGPa) * float64(iCm4))
	ans := fmt3(deltaMm)
	q := fmt.Sprintf("Uma viga em balanço de comprimento %s m tem módulo de Young %d GPa e segundo momento de área %d cm⁴. Uma carga pontual de %d N atua em sua extremidade livre. Calcule a deflexão em mm no ponto %s m a partir do apoio fixo; pela reciprocidade de Maxwell-Betti, isso é igual à deflexão na extremidade produzida pela mesma carga aplicada ali.", fmt2(L), eGPa, iCm4, pN, fmt2(a))
	ex := fmt.Sprintf("A flexibilidade cruzada dá $\\delta(a) = Pa^2(3L-a)/(6EI) = %s$ mm.", ans)
	return mkProblem(cid, "elas_energy_betti_deflection", kp, q, ans, ex, meta("mm", "L", "deflexão transversal positiva", "viga em balanço com duas estações de carga recíprocas", "viga de Euler-Bernoulli elástica linear obedecendo à reciprocidade de Maxwell-Betti", "a -> L recupera a deflexão da ponta"), map[string]string{
		"P_N":   strconv.Itoa(pN),
		"L_m":   fmt2(L),
		"a_m":   fmt2(a),
		"E_GPa": strconv.Itoa(eGPa),
		"I_cm4": strconv.Itoa(iCm4),
	})
}

// 29. fluids.elas.elastic_waves

func genElasticWavesKP1(cid string, kp int) generator.Problem {
	// Longitudinal P-wave speed c_p = sqrt((lambda+2 mu)/rho).
	lambda := limit(1, 200)
	mu := limit(1, 200)
	rho := limit(1000, 8000)
	cp := math.Sqrt((float64(lambda) + 2.0*float64(mu)) * 1e9 / float64(rho))
	ans := fmt2(cp)
	q := fmt.Sprintf("Um meio elástico isotrópico tem parâmetros de Lamé $\\lambda = %d$ GPa e $\\mu = %d$ GPa com densidade %d kg/m³. Calcule a velocidade da onda P longitudinal em m/s.", lambda, mu, rho)
	ex := fmt.Sprintf("A velocidade da onda longitudinal é $c_p = \\sqrt{(\\lambda+2\\mu)/\\rho} = %s$ m/s.", ans)
	return mkProblem(cid, "elas_waves_p_speed", kp, q, ans, ex, meta("m/s", "L T^-1", "velocidade de onda positiva", "meio homogêneo isotrópico ilimitado", "elastodinâmica linear de pequenas deformações sem dispersão", "meio mais rígido ou densidade menor aumenta a velocidade"), map[string]string{
		"lambda_GPa": strconv.Itoa(lambda),
		"mu_GPa":     strconv.Itoa(mu),
		"rho_kgm3":   strconv.Itoa(rho),
	})
}

func genElasticWavesKP2(cid string, kp int) generator.Problem {
	// Transverse S-wave speed c_s = sqrt(mu/rho).
	mu := limit(1, 200)
	rho := limit(1000, 8000)
	cs := math.Sqrt(float64(mu) * 1e9 / float64(rho))
	ans := fmt2(cs)
	q := fmt.Sprintf("Um meio elástico sólido tem módulo de cisalhamento %d GPa e densidade %d kg/m³. Calcule a velocidade da onda S transversal em m/s.", mu, rho)
	ex := fmt.Sprintf("A velocidade da onda de cisalhamento é $c_s = \\sqrt{\\mu/\\rho} = %s$ m/s.", ans)
	return mkProblem(cid, "elas_waves_s_speed", kp, q, ans, ex, meta("m/s", "L T^-1", "velocidade de onda de cisalhamento positiva", "meio homogêneo isotrópico ilimitado", "elastodinâmica linear com deformação puramente de cisalhamento", "mu -> 0 elimina as ondas de cisalhamento"), map[string]string{
		"mu_GPa":   strconv.Itoa(mu),
		"rho_kgm3": strconv.Itoa(rho),
	})
}

func genElasticWavesKP3(cid string, kp int) generator.Problem {
	// P-wave arrival time from E, nu, rho, distance.
	eGPa := limit(10, 300)
	nuHund := limit(10, 45)
	rho := limit(1000, 8000)
	distKm := limit(1, 100)
	nu := float64(nuHund) / 100.0
	cp := math.Sqrt(float64(eGPa) * 1e9 * (1.0 - nu) / (float64(rho) * (1.0 + nu) * (1.0 - 2.0*nu)))
	timeMs := float64(distKm) * 1000.0 / cp * 1000.0
	ans := fmt2(timeMs)
	q := fmt.Sprintf("Uma massa rochosa tem módulo de Young %d GPa, coeficiente de Poisson %s e densidade %d kg/m³. Uma onda P sísmica percorre %d km. Calcule seu tempo de percurso em ms.", eGPa, fmt2(nu), rho, distKm)
	ex := fmt.Sprintf("Usando $c_p = \\sqrt{E(1-\\nu)/[\\rho(1+\\nu)(1-2\\nu)]}$ e $t = d/c_p$ obtém-se %s ms.", ans)
	return mkProblem(cid, "elas_waves_p_arrival_time", kp, q, ans, ex, meta("ms", "T", "tempo de percurso positivo", "caminho de raio unidimensional na massa rochosa", "semiespaço elástico homogêneo isotrópico", "distância -> 0 resulta em tempo de percurso nulo"), map[string]string{
		"E_GPa":    strconv.Itoa(eGPa),
		"nu":       fmt2(nu),
		"rho_kgm3": strconv.Itoa(rho),
		"d_km":     strconv.Itoa(distKm),
	})
}

// 30. fluids.elas.buckling_euler

func genBucklingKP1(cid string, kp int) generator.Problem {
	// Pinned-pinned Euler load P_cr = pi^2 E I / L^2.
	eGPa := limit(10, 210)
	iCm4 := limit(1, 500)
	lTenth := limit(5, 100)
	L := float64(lTenth) / 10.0
	pCrKN := math.Pi * math.Pi * float64(eGPa) * float64(iCm4) / (100.0 * L * L)
	ans := fmt2(pCrKN)
	q := fmt.Sprintf("Uma coluna biarticulada de comprimento %s m tem módulo de Young %d GPa e momento de inércia de área %d cm⁴. Calcule sua carga crítica de flambagem de Euler em kN.", fmt2(L), eGPa, iCm4)
	ex := fmt.Sprintf("Para extremidades biarticuladas, $P_{cr} = \\pi^2 EI/L^2 = %s$ kN.", ans)
	return mkProblem(cid, "elas_buckling_pinned_load", kp, q, ans, ex, meta("kN", "M L T^-2", "carga de flambagem compressiva positiva", "eixo da coluna unidimensional", "coluna de Euler ideal com extremidades biarticuladas e resposta elástica", "L -> infinito resulta em carga crítica nula"), map[string]string{
		"E_GPa": strconv.Itoa(eGPa),
		"I_cm4": strconv.Itoa(iCm4),
		"L_m":   fmt2(L),
	})
}

func genBucklingKP2(cid string, kp int) generator.Problem {
	// Effective length factor K for boundary conditions.
	eGPa := limit(10, 210)
	iCm4 := limit(1, 500)
	lTenth := limit(5, 100)
	bcNames := []string{"biarticulada", "engastada-livre", "engastada-articulada", "engastada-engastada"}
	bcKs := []string{"1.00", "2.00", "0.70", "0.50"}
	idx := limit(0, len(bcNames)-1)
	kStr := bcKs[idx]
	kVal := []float64{1.0, 2.0, 0.7, 0.5}[idx]
	L := float64(lTenth) / 10.0
	pCrKN := math.Pi * math.Pi * float64(eGPa) * float64(iCm4) / (100.0 * math.Pow(kVal*L, 2))
	ans := fmt2(pCrKN)
	q := fmt.Sprintf("Uma coluna de comprimento %s m com extremidades %s tem módulo de Young %d GPa e momento de inércia de área %d cm⁴. Usando o fator de comprimento efetivo K = %s, calcule a carga crítica de flambagem de Euler em kN.", fmt2(L), bcNames[idx], eGPa, iCm4, kStr)
	ex := fmt.Sprintf("O comprimento efetivo é $KL$ com $K = %s$, então $P_{cr} = \\pi^2 EI/(KL)^2 = %s$ kN.", kStr, ans)
	return mkProblem(cid, "elas_buckling_effective_length", kp, q, ans, ex, meta("kN", "M L T^-2", "carga de flambagem compressiva positiva", "eixo da coluna unidimensional", "coluna de Euler ideal com as restrições de extremidade indicadas", "K = 1 recupera a carga biarticulada"), map[string]string{
		"E_GPa":    strconv.Itoa(eGPa),
		"I_cm4":    strconv.Itoa(iCm4),
		"L_m":      fmt2(L),
		"K_factor": kStr,
		"boundary": bcNames[idx],
	})
}

func genBucklingKP3(cid string, kp int) generator.Problem {
	// Critical buckling stress for solid circular column: sigma_cr = pi^2 E (R/2)^2/L^2.
	eGPa := limit(10, 210)
	rMm := limit(5, 100)
	lTenth := limit(5, 100)
	L := float64(lTenth) / 10.0
	rg := (float64(rMm) * 1e-3) / 2.0
	sigmaMPa := math.Pi * math.Pi * float64(eGPa) * 1e9 * rg * rg / (L * L) / 1e6
	ans := fmt2(sigmaMPa)
	q := fmt.Sprintf("Uma coluna circular maciça de raio %d mm e comprimento %s m tem módulo de Young %d GPa e extremidades biarticuladas. Usando o raio de giração $r_g = R/2$, calcule a tensão crítica de flambagem em MPa.", rMm, fmt2(L), eGPa)
	ex := fmt.Sprintf("A tensão de Euler é $\\sigma_{cr} = \\pi^2 E (r_g/L)^2 = %s$ MPa.", ans)
	return mkProblem(cid, "elas_buckling_critical_stress", kp, q, ans, ex, meta("MPa", "M L^-1 T^-2", "tensão crítica de compressão positiva", "eixo da coluna unidimensional", "coluna esbelta de Euler com seção transversal circular maciça", "L -> infinito resulta em tensão crítica nula"), map[string]string{
		"E_GPa": strconv.Itoa(eGPa),
		"R_mm":  strconv.Itoa(rMm),
		"L_m":   fmt2(L),
	})
}
