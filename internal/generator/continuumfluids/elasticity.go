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
	q := fmt.Sprintf("A steel rod with Young's modulus %d GPa and original length %d mm stretches by %d micrometers under axial load. Compute the axial stress in MPa.", eGPa, lMm, dlUm)
	ex := fmt.Sprintf("Axial strain is $\\varepsilon = \\Delta L/L = (%d\\times 10^{-6})/(%d\\times 10^{-3})$, so $\\sigma = E\\varepsilon = %s$ MPa.", dlUm, lMm, ans)
	return mkProblem(cid, "elas_hooke_uniaxial_stress", kp, q, ans, ex, meta("MPa", "M L^-1 T^-2", "tensile stress positive", "one-dimensional axial rod coordinate", "small-strain isotropic linear elasticity in uniaxial tension", "delta L = 0 gives zero stress"), map[string]string{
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
	q := fmt.Sprintf("An isotropic elastic solid has Young's modulus %d GPa and Poisson's ratio %s. It carries a shear strain of %s. Compute the shear stress in MPa.", eGPa, fmt2(nu), fmt3(gamma))
	ex := fmt.Sprintf("The shear modulus is $G = E/[2(1+\\nu)] = %s$ MPa, so $\\tau = G\\gamma = %s$ MPa.", fmt2(GMPa), ans)
	return mkProblem(cid, "elas_hooke_shear_stress", kp, q, ans, ex, meta("MPa", "M L^-1 T^-2", "signed shear stress", "isotropic material point", "small-strain isotropic linear elasticity", "gamma = 0 gives zero shear stress"), map[string]string{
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
	q := fmt.Sprintf("A liquid volume of %d L is compressed by an excess pressure of %d MPa. Its bulk modulus is %d GPa. Compute the magnitude of the volume decrease in mL.", v0L, pMPa, kGPa)
	ex := fmt.Sprintf("The volumetric strain magnitude is $\\Delta V/V = p/K$, so $\\Delta V = %d \\times (%d\\times 10^6)/(%d\\times 10^9) = %s$ mL.", v0L, pMPa, kGPa, ans)
	return mkProblem(cid, "elas_hooke_bulk_compression", kp, q, ans, ex, meta("mL", "L³", "compression magnitude positive", "hydrostatic compression of a bulk volume", "linear elastic bulk response at small volumetric strain", "p = 0 gives zero volume change"), map[string]string{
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
	q := fmt.Sprintf("An isotropic linear elastic material has Young's modulus %d GPa and Poisson's ratio %s. Compute the first Lame parameter $\\lambda$ in GPa.", eGPa, fmt2(nu))
	ex := fmt.Sprintf("Using $\\lambda = E\\nu/[(1+\\nu)(1-2\\nu)]$ gives $\\lambda = %s$ GPa.", ans)
	return mkProblem(cid, "elas_lame_lambda", kp, q, ans, ex, meta("GPa", "M L^-1 T^-2", "positive for nu between 0 and 0.5", "isotropic material point", "isotropic linear elasticity with -1 < nu < 0.5", "nu -> 0 gives lambda -> 0"), map[string]string{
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
	q := fmt.Sprintf("An isotropic solid has Lame parameters $\\lambda = %d$ GPa and $\\mu = %d$ GPa. Compute Young's modulus $E = \\mu(3\\lambda + 2\\mu)/(\\lambda + \\mu)$ in GPa.", lambda, mu)
	ex := fmt.Sprintf("Substituting the Lame parameters gives $E = %s$ GPa.", ans)
	return mkProblem(cid, "elas_lame_young_from_lame", kp, q, ans, ex, meta("GPa", "M L^-1 T^-2", "positive Young modulus", "isotropic material point", "isotropic linear elasticity with positive Lame parameters", "lambda -> 0 gives E -> 3 mu"), map[string]string{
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
	q := fmt.Sprintf("A linear elastic solid has Young's modulus %d GPa and Poisson's ratio %s. Compute its bulk modulus $K = E/[3(1-2\\nu)]$ in GPa.", eGPa, fmt2(nu))
	ex := fmt.Sprintf("Evaluating $K = E/[3(1-2\\nu)]$ yields %s GPa.", ans)
	return mkProblem(cid, "elas_lame_bulk_modulus", kp, q, ans, ex, meta("GPa", "M L^-1 T^-2", "positive bulk modulus", "hydrostatic material point", "isotropic linear elasticity with nu < 0.5", "nu -> 0.5 gives K -> infinity incompressible limit"), map[string]string{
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
	q := fmt.Sprintf("A static isotropic elastic solid has $\\lambda = %d$ GPa and $\\mu = %d$ GPa. Its displacement field is $u_x = %s x^2$ and $u_y = %s y^2$ with x and y in m. Compute the magnitude of the required body force per unit volume in GN/m³ from the Navier-Cauchy equations.", lambda, mu, fmt2(a), fmt2(b))
	ex := fmt.Sprintf("Static equilibrium requires $\\mathbf{f} = -(\\lambda+\\mu)\\nabla(\\nabla\\cdot\\mathbf{u}) - \\mu\\nabla^2\\mathbf{u}$, whose magnitude here is $2(\\lambda+2\\mu)\\sqrt{a^2+b^2} = %s$ GN/m³.", ans)
	return mkProblem(cid, "elas_navier_cauchy_quadratic_force", kp, q, ans, ex, meta("GN/m³", "M L^-2 T^-2", "positive magnitude of body force", "two-dimensional Cartesian displacement field", "static homogeneous isotropic linear elasticity", "zero displacement gradients give zero body force"), map[string]string{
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
	q := fmt.Sprintf("A static elastic solid has $\\lambda = %d$ GPa and $\\mu = %d$ GPa. Its displacement field is $u_x = %s x y$ and $u_y = %s x^2$ with x and y in m. Compute the y component of the required body force per unit volume in GN/m³ from static Navier-Cauchy equilibrium.", lambda, mu, fmt2(a), fmt2(b))
	ex := fmt.Sprintf("Evaluating $-(\\lambda+\\mu)\\partial_y(\\nabla\\cdot u) - \\mu\\nabla^2 u_y$ gives $f_y = -[(\\lambda+\\mu)a + 2\\mu b] = %s$ GN/m³.", ans)
	return mkProblem(cid, "elas_navier_cauchy_cubic_force", kp, q, ans, ex, meta("GN/m³", "M L^-2 T^-2", "signed body force component", "two-dimensional Cartesian displacement field", "static homogeneous isotropic linear elasticity", "zero gradients give zero body force"), map[string]string{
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
	q := fmt.Sprintf("An isotropic elastic solid with $\\lambda = %d$ GPa and $\\mu = %d$ GPa is constrained to uniaxial strain of %s. Compute the axial stress in MPa from the isotropic Navier-Cauchy constitutive relation.", lambda, mu, fmt3(eps))
	ex := fmt.Sprintf("For uniaxial strain with zero lateral strain the axial stress is $\\sigma = (\\lambda + 2\\mu)\\varepsilon = %s$ MPa.", ans)
	return mkProblem(cid, "elas_navier_cauchy_uniaxial_stress", kp, q, ans, ex, meta("MPa", "M L^-1 T^-2", "tensile stress positive", "one-dimensional constrained column", "isotropic linear elasticity with lateral displacement restrained", "epsilon = 0 gives zero stress"), map[string]string{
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
	q := fmt.Sprintf("A planar strain field is $\\varepsilon_{xx} = %s y^2$, $\\varepsilon_{yy} = %s x^2$ and $\\varepsilon_{xy} = %s x y$ with x and y in m. Compute the Saint-Venant compatibility residual $\\partial_{yy}\\varepsilon_{xx} + \\partial_{xx}\\varepsilon_{yy} - 2\\partial_{xy}\\varepsilon_{xy}$ in 1/m².", fmt2(a), fmt2(b), fmt2(c))
	ex := fmt.Sprintf("Differentiating twice gives $2a + 2b - 2c = 2(%s) + 2(%s) - 2(%s) = %s$ 1/m².", fmt2(a), fmt2(b), fmt2(c), ans)
	return mkProblem(cid, "elas_compat_2d_residual", kp, q, ans, ex, meta("m^-2", "L^-2", "signed compatibility residual", "two-dimensional Cartesian strain field", "smooth infinitesimal strain field compatibility test", "residual zero means a compatible strain field"), map[string]string{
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
	q := fmt.Sprintf("An axisymmetric displacement field is $u_r = %s r + %s/r$ with r in m and radial displacement in m. Compute the hoop strain $\\varepsilon_{\\theta\\theta} = u_r/r$ at r = %s m.", fmt2(a), fmt2(b), fmt2(r))
	ex := fmt.Sprintf("The hoop strain is $\\varepsilon_{\\theta\\theta} = a + b/r^2 = %s + %s/%s^2 = %s$.", fmt2(a), fmt2(b), fmt2(r), ans)
	return mkProblem(cid, "elas_compat_axisymmetric_hoop", kp, q, ans, ex, meta("1", "dimensionless", "signed hoop strain", "axisymmetric cylindrical coordinates", "smooth radial displacement compatible with single-valued displacement", "r -> infinity gives hoop strain a"), map[string]string{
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
	q := fmt.Sprintf("A compatible displacement field is $u_x = %s x y^2$ and $u_y = %s x^2 y$ with x and y in m. Compute the engineering shear strain $\\gamma_{xy} = \\partial_y u_x + \\partial_x u_y$ at x = %s m and y = %s m.", fmt2(a), fmt2(b), fmt2(x), fmt2(y))
	ex := fmt.Sprintf("Differentiating the displacement gives $\\gamma_{xy} = 2(a+b)xy = %s$.", ans)
	return mkProblem(cid, "elas_compat_displacement_shear", kp, q, ans, ex, meta("1", "dimensionless", "signed engineering shear strain", "two-dimensional Cartesian displacement field", "small-strain compatible displacement field", "x = 0 or y = 0 gives zero shear"), map[string]string{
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
	q := fmt.Sprintf("A plane stress field is generated by the Airy function $\\phi = %d x^2 y + %d x y^2$ with x and y in m and coefficients in N/m³. Compute the shear stress $\\sigma_{xy} = -\\partial_{xy}\\phi$ at x = %s m and y = %s m in Pa.", a, b, fmt2(x), fmt2(y))
	ex := fmt.Sprintf("Mixed differentiation gives $\\sigma_{xy} = -(2a x + 2b y) = %s$ Pa.", ans)
	return mkProblem(cid, "elas_airy_shear_stress", kp, q, ans, ex, meta("Pa", "M L^-1 T^-2", "signed shear stress", "two-dimensional Cartesian stress field", "plane stress or plane strain equilibrium without body force", "a = b = 0 gives zero stress"), map[string]string{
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
	q := fmt.Sprintf("An Airy stress function has polynomial form $\\phi = %s x^4 + %s x^2 y^2 + %s y^4$ with x and y in m. Compute its biharmonic residual $\\nabla^4 \\phi$ in N/m⁴.", fmt2(a), fmt2(b), fmt2(c))
	ex := fmt.Sprintf("Fourth derivatives give $\\partial_{xxxx}\\phi = 24a$, $\\partial_{xxyy}\\phi = 4b$ and $\\partial_{yyyy}\\phi = 24c$, so $\\nabla^4\\phi = 24a + 8b + 24c = %s$ N/m⁴.", ans)
	return mkProblem(cid, "elas_airy_biharmonic_residual", kp, q, ans, ex, meta("N/m⁴", "M L^-3 T^-2", "signed biharmonic residual", "two-dimensional Cartesian plane", "smooth Airy stress function in equilibrium", "biharmonic residual zero gives a compatible plane stress field"), map[string]string{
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
	q := fmt.Sprintf("An elastic solid has Young's modulus %d GPa and Poisson's ratio %s. Compute the plane-strain effective modulus $E' = E/(1-\\nu^2)$ in GPa.", eGPa, fmt2(nu))
	ex := fmt.Sprintf("The plane-strain effective modulus is $E/(1-\\nu^2) = %s$ GPa, larger than E because out-of-plane strain is suppressed.", ans)
	return mkProblem(cid, "elas_airy_plane_strain_modulus", kp, q, ans, ex, meta("GPa", "M L^-1 T^-2", "positive effective modulus", "plane strain with suppressed out-of-plane strain", "isotropic linear elasticity in plane strain", "nu -> 0 gives E' -> E"), map[string]string{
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
	q := fmt.Sprintf("A cantilever beam of length %s m has Young's modulus %d GPa and second moment of area %d cm⁴. A point load of %d N acts at its free end. Compute the tip deflection in mm from Euler-Bernoulli beam theory.", fmt2(L), eGPa, iCm4, pN)
	ex := fmt.Sprintf("For a cantilever with an end load, $\\delta = PL^3/(3EI) = %s$ mm.", ans)
	return mkProblem(cid, "elas_beam_cantilever_point", kp, q, ans, ex, meta("mm", "L", "positive deflection along load", "one-dimensional beam axis with small transverse deflection", "slender Euler-Bernoulli beam with linear elasticity", "P -> 0 gives zero deflection"), map[string]string{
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
	q := fmt.Sprintf("A simply supported rectangular beam of length %s m carries a uniform load of %d N/m. Its cross-section is %d mm wide and %d mm deep. Compute the maximum bending stress in MPa.", fmt2(L), wNm, bMm, hMm)
	ex := fmt.Sprintf("The peak moment is $wL^2/8$, and for a rectangle $\\sigma = 6M/(bh^2) = %s$ MPa.", ans)
	return mkProblem(cid, "elas_beam_simply_supported_stress", kp, q, ans, ex, meta("MPa", "M L^-1 T^-2", "tensile and compressive extreme-fiber stress", "beam axis with transverse uniform load", "Euler-Bernoulli beam with rectangular cross-section", "w -> 0 gives zero stress"), map[string]string{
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
	q := fmt.Sprintf("A cantilever beam of length %s m carries a uniform load of %d N/m. Its Young's modulus is %d GPa and its second moment of area equals %d cm⁴. Compute the free-end deflection in mm.", fmt2(L), wNm, eGPa, iCm4)
	ex := fmt.Sprintf("For a uniformly loaded cantilever, $\\delta = wL^4/(8EI) = %s$ mm.", ans)
	return mkProblem(cid, "elas_beam_cantilever_uniform", kp, q, ans, ex, meta("mm", "L", "positive downward deflection", "one-dimensional beam axis with distributed transverse load", "slender Euler-Bernoulli beam with uniform load", "w -> 0 gives zero deflection"), map[string]string{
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
	q := fmt.Sprintf("A solid circular shaft of radius %s mm transmits a torque of %d N m. Compute the maximum shear stress in MPa.", fmt2(float64(rHund)/100.0), tNm)
	ex := fmt.Sprintf("With polar second moment $J = \\pi R^4/2$, the outer-fiber stress is $\\tau_{max} = T R/J = 2T/(\\pi R^3) = %s$ MPa.", ans)
	return mkProblem(cid, "elas_torsion_max_shear", kp, q, ans, ex, meta("MPa", "M L^-1 T^-2", "positive shear magnitude", "circular cross-section radial coordinate", "Saint-Venant torsion of a solid circular elastic shaft", "R -> infinity gives zero stress for fixed torque"), map[string]string{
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
	q := fmt.Sprintf("A solid circular shaft of length %s m and radius %s mm has shear modulus %d GPa. It carries a torque of %d N m. Compute the angle of twist in degrees.", fmt2(L), fmt2(float64(rHund)/100.0), gGPa, tNm)
	ex := fmt.Sprintf("The twist is $\\phi = T L/(GJ)$ with $J = \\pi R^4/2$, giving %s degrees.", ans)
	return mkProblem(cid, "elas_torsion_twist_angle", kp, q, ans, ex, meta("deg", "1", "positive twist in torque direction", "shaft axis with circular cross-section", "linear elastic circular shaft in pure torsion", "T -> 0 gives zero twist"), map[string]string{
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
	q := fmt.Sprintf("A circular shaft of radius %s mm is made of material with shear modulus %d GPa. Compute its torsional rigidity $GJ$ in kN m² using $J = \\pi R^4/2$.", fmt2(float64(rHund)/100.0), gGPa)
	ex := fmt.Sprintf("The polar second moment is $J = \\pi R^4/2$, so $GJ = %s$ kN m².", ans)
	return mkProblem(cid, "elas_torsion_rigidity", kp, q, ans, ex, meta("kN m²", "M L³ T^-2", "positive torsional stiffness", "circular shaft cross-section", "Saint-Venant torsion with Prandtl stress function", "R -> 0 gives zero rigidity"), map[string]string{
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
	q := fmt.Sprintf("An elastic material with Young's modulus %d GPa is loaded to an axial stress of %d MPa. Compute the uniaxial elastic strain energy density $u = \\sigma^2/(2E)$ in kJ/m³.", eGPa, sigmaMPa)
	ex := fmt.Sprintf("The strain energy density is $u = (%d\\times 10^6)^2/[2(%d\\times 10^9)] = %s$ kJ/m³.", sigmaMPa, eGPa, ans)
	return mkProblem(cid, "elas_energy_uniaxial_density", kp, q, ans, ex, meta("kJ/m³", "M L^-1 T^-2", "nonnegative stored energy density", "uniaxial stress state", "linear elastic material below yield", "sigma = 0 gives zero stored energy"), map[string]string{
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
	q := fmt.Sprintf("A bar of length %s m has Young's modulus %d GPa and cross-sectional area %d cm². It carries an axial tensile force of %d kN. Compute its elastic strain energy in J.", fmt2(L), eGPa, aCm2, pKN)
	ex := fmt.Sprintf("For a uniform axial bar $U = P^2 L/(2EA) = %s$ J.", ans)
	return mkProblem(cid, "elas_energy_axial_bar", kp, q, ans, ex, meta("J", "M L² T^-2", "nonnegative stored energy", "one-dimensional axial bar", "linear elastic bar with uniform axial force", "P = 0 gives zero energy"), map[string]string{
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
	q := fmt.Sprintf("A cantilever of length %s m has Young's modulus %d GPa and second moment of area %d cm⁴. A point load of %d N acts at its free end. Compute the deflection in mm at the point %s m from the fixed support; by Maxwell-Betti reciprocity this equals the tip deflection produced by the same load applied there.", fmt2(L), eGPa, iCm4, pN, fmt2(a))
	ex := fmt.Sprintf("The cross flexibility gives $\\delta(a) = Pa^2(3L-a)/(6EI) = %s$ mm.", ans)
	return mkProblem(cid, "elas_energy_betti_deflection", kp, q, ans, ex, meta("mm", "L", "positive transverse deflection", "cantilever beam with two reciprocal load stations", "linear elastic Euler-Bernoulli beam obeying Maxwell-Betti reciprocity", "a -> L recovers tip deflection"), map[string]string{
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
	q := fmt.Sprintf("An isotropic elastic medium has Lame parameters $\\lambda = %d$ GPa and $\\mu = %d$ GPa with density %d kg/m³. Compute the longitudinal P-wave speed in m/s.", lambda, mu, rho)
	ex := fmt.Sprintf("The longitudinal wave speed is $c_p = \\sqrt{(\\lambda+2\\mu)/\\rho} = %s$ m/s.", ans)
	return mkProblem(cid, "elas_waves_p_speed", kp, q, ans, ex, meta("m/s", "L T^-1", "positive wave speed", "unbounded homogeneous isotropic medium", "small-strain linear elastodynamics without dispersion", "stiffer medium or lower density increases speed"), map[string]string{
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
	q := fmt.Sprintf("A solid elastic medium has shear modulus %d GPa and density %d kg/m³. Compute the transverse S-wave speed in m/s.", mu, rho)
	ex := fmt.Sprintf("The shear wave speed is $c_s = \\sqrt{\\mu/\\rho} = %s$ m/s.", ans)
	return mkProblem(cid, "elas_waves_s_speed", kp, q, ans, ex, meta("m/s", "L T^-1", "positive shear wave speed", "unbounded homogeneous isotropic medium", "linear elastodynamics with purely shear deformation", "mu -> 0 eliminates shear waves"), map[string]string{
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
	q := fmt.Sprintf("A rock mass has Young's modulus %d GPa, Poisson's ratio %s and density %d kg/m³. A seismic P-wave travels %d km. Compute its travel time in ms.", eGPa, fmt2(nu), rho, distKm)
	ex := fmt.Sprintf("Using $c_p = \\sqrt{E(1-\\nu)/[\\rho(1+\\nu)(1-2\\nu)]}$ and $t = d/c_p$ gives %s ms.", ans)
	return mkProblem(cid, "elas_waves_p_arrival_time", kp, q, ans, ex, meta("ms", "T", "positive travel time", "one-dimensional ray path in rock mass", "homogeneous isotropic elastic half-space", "distance -> 0 gives zero travel time"), map[string]string{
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
	q := fmt.Sprintf("A pinned-pinned column of length %s m has Young's modulus %d GPa and second moment of area %d cm⁴. Compute its Euler critical buckling load in kN.", fmt2(L), eGPa, iCm4)
	ex := fmt.Sprintf("For pinned-pinned ends, $P_{cr} = \\pi^2 EI/L^2 = %s$ kN.", ans)
	return mkProblem(cid, "elas_buckling_pinned_load", kp, q, ans, ex, meta("kN", "M L T^-2", "positive compressive buckling load", "one-dimensional column axis", "ideal Euler column with pinned ends and elastic response", "L -> infinity gives zero critical load"), map[string]string{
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
	bcNames := []string{"pinned-pinned", "fixed-free", "fixed-pinned", "fixed-fixed"}
	bcKs := []string{"1.00", "2.00", "0.70", "0.50"}
	idx := limit(0, len(bcNames)-1)
	kStr := bcKs[idx]
	kVal := []float64{1.0, 2.0, 0.7, 0.5}[idx]
	L := float64(lTenth) / 10.0
	pCrKN := math.Pi * math.Pi * float64(eGPa) * float64(iCm4) / (100.0 * math.Pow(kVal*L, 2))
	ans := fmt2(pCrKN)
	q := fmt.Sprintf("A column of length %s m with %s ends has Young's modulus %d GPa and second moment of area %d cm⁴. Using effective length factor K = %s, compute the Euler critical buckling load in kN.", fmt2(L), bcNames[idx], eGPa, iCm4, kStr)
	ex := fmt.Sprintf("The effective length is $KL$ with $K = %s$, so $P_{cr} = \\pi^2 EI/(KL)^2 = %s$ kN.", kStr, ans)
	return mkProblem(cid, "elas_buckling_effective_length", kp, q, ans, ex, meta("kN", "M L T^-2", "positive compressive buckling load", "one-dimensional column axis", "ideal Euler column with stated end restraints", "K = 1 recovers pinned-pinned load"), map[string]string{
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
	q := fmt.Sprintf("A solid circular column of radius %d mm and length %s m has Young's modulus %d GPa and pinned ends. Using radius of gyration $r_g = R/2$, compute the critical buckling stress in MPa.", rMm, fmt2(L), eGPa)
	ex := fmt.Sprintf("The Euler stress is $\\sigma_{cr} = \\pi^2 E (r_g/L)^2 = %s$ MPa.", ans)
	return mkProblem(cid, "elas_buckling_critical_stress", kp, q, ans, ex, meta("MPa", "M L^-1 T^-2", "positive compressive critical stress", "one-dimensional column axis", "slender Euler column with solid circular cross-section", "L -> infinity gives zero critical stress"), map[string]string{
		"E_GPa": strconv.Itoa(eGPa),
		"R_mm":  strconv.Itoa(rMm),
		"L_m":   fmt2(L),
	})
}
