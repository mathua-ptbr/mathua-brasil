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
	q := fmt.Sprintf("An inviscid liquid of density %d kg/m³ accelerates horizontally from pressure %d kPa to %d kPa over a length of %s m. Using the Euler equation, compute the acceleration in m/s².", rho, p1, p2, fmt2(L))
	ex := fmt.Sprintf("The one-dimensional Euler equation gives $a = (p_1 - p_2)/(\\rho L) = %s$ m/s².", ans)
	return mkProblem(cid, "iv_euler_pressure_accel", kp, q, ans, ex, meta("m s^-2", "L T^-2", "positive along pressure drop", "one-dimensional horizontal streamline", "steady inviscid flow with uniform density", "p1 = p2 gives zero acceleration"), map[string]string{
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
	q := fmt.Sprintf("A fluid of density %d kg/m³ has a vertical pressure gradient $dp/dz = %d$ Pa/m, where z points upward. Using the Euler equation with $g = 9.81$ m/s², compute the vertical acceleration in m/s².", rho, dpdz)
	ex := fmt.Sprintf("For inviscid vertical motion $a_z = -(1/\\rho)dp/dz - g = %s$ m/s².", ans)
	return mkProblem(cid, "iv_euler_vertical_gravity", kp, q, ans, ex, meta("m s^-2", "L T^-2", "positive upward", "vertical z coordinate", "steady inviscid flow with constant density", "hydrostatic dp/dz = -rho g gives zero acceleration"), map[string]string{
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
	q := fmt.Sprintf("A steady inviscid stream of density %d kg/m³ follows a curved streamline of radius %s m at speed %s m/s. Compute the normal pressure gradient magnitude $|\\partial p/\\partial n|$ in Pa/m from the Euler equation in streamline coordinates.", rho, fmt2(R), fmt2(v))
	ex := fmt.Sprintf("Balancing centripetal acceleration gives $|\\partial p/\\partial n| = \\rho v^2/R = %s$ Pa/m.", ans)
	return mkProblem(cid, "iv_euler_curved_pressure", kp, q, ans, ex, meta("Pa/m", "M L^-2 T^-2", "positive pressure increases toward center of curvature", "streamline coordinates with normal n", "steady inviscid flow along a circular streamline", "R -> infinity gives zero normal gradient"), map[string]string{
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
	q := fmt.Sprintf("Water with density %d kg/m³ flows along a streamline from station 1 at %d kPa and %s m/s to station 2 at %s m/s and elevation %s m higher. Using Bernoulli's equation with $g = 9.81$ m/s², compute the pressure at station 2 in kPa.", rho, p1, fmt2(v1), fmt2(v2), fmt2(dz))
	ex := fmt.Sprintf("Bernoulli's equation gives $p_2 = p_1 + \\frac{1}{2}\\rho(v_1^2 - v_2^2) - \\rho g \\Delta z = %s$ kPa.", ans)
	return mkProblem(cid, "iv_bernoulli_pressure", kp, q, ans, ex, meta("kPa", "M L^-1 T^-2", "positive absolute pressure", "streamline coordinate with elevation z", "steady incompressible inviscid flow along a streamline", "v1 = v2 and dz = 0 give p2 = p1"), map[string]string{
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
	q := fmt.Sprintf("A tank with liquid depth %s m discharges through a circular orifice of diameter %d cm with discharge coefficient %s. Using Torricelli's law and $g = 9.81$ m/s², compute the flow rate in L/s.", fmt2(h), dCm, fmt2(cd))
	ex := fmt.Sprintf("The efflux speed is $\\sqrt{2gh}$ and $Q = C_d A\\sqrt{2gh} = %s$ L/s.", ans)
	return mkProblem(cid, "iv_bernoulli_torricelli_efflux", kp, q, ans, ex, meta("L/s", "L³ T^-1", "positive outflow rate", "vertical tank with bottom orifice", "quasi-steady inviscid efflux corrected by discharge coefficient", "h -> 0 gives zero flow rate"), map[string]string{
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
	q := fmt.Sprintf("A Venturi meter with inlet diameter %d mm and throat diameter %d mm carries liquid of density %d kg/m³. The pressure drop between inlet and throat is %d kPa. Compute the ideal volumetric flow rate in L/s.", d1Mm, d2Mm, rho, dpKPa)
	ex := fmt.Sprintf("Bernoulli plus continuity gives $Q = A_2\\sqrt{2\\Delta p/[\\rho(1-(A_2/A_1)^2)]} = %s$ L/s.", ans)
	return mkProblem(cid, "iv_bernoulli_venturi_flow", kp, q, ans, ex, meta("L/s", "L³ T^-1", "positive flow from inlet to throat", "axisymmetric Venturi tube", "steady incompressible inviscid flow with uniform profiles", "delta p = 0 gives zero flow"), map[string]string{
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
	q := fmt.Sprintf("A material loop in inviscid barotropic flow encloses an area of %d cm² with uniform vorticity %s 1/s. Under incompressible deformation the loop area becomes %d cm². By Kelvin's theorem compute the new vorticity in 1/s.", a1, fmt2(omega1), a2)
	ex := fmt.Sprintf("Kelvin's theorem keeps $\\Gamma = \\omega A$ constant, so $\\omega_2 = \\omega_1 A_1/A_2 = %s$ 1/s.", ans)
	return mkProblem(cid, "iv_kelvin_circulation_area", kp, q, ans, ex, meta("s^-1", "T^-1", "signed vorticity", "material loop in two-dimensional flow", "inviscid barotropic flow with conservative body forces", "A2 = A1 preserves vorticity"), map[string]string{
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
	q := fmt.Sprintf("An incompressible vortex tube has vorticity %s 1/s when its length is %d cm. It is stretched to a length of %d cm along its axis. Using Helmholtz vortex stretching, compute the new axial vorticity in 1/s.", fmt2(omega1), l1, l2)
	ex := fmt.Sprintf("Helmholtz's theorems with incompressibility give $\\omega_2 = \\omega_1 L_2/L_1 = %s$ 1/s.", ans)
	return mkProblem(cid, "iv_kelvin_helmholtz_stretching", kp, q, ans, ex, meta("s^-1", "T^-1", "signed axial vorticity", "material vortex tube axis", "incompressible inviscid flow with frozen vortex lines", "L2 = L1 preserves vorticity"), map[string]string{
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
	q := fmt.Sprintf("A material loop of area %s m² lies in a fluid of density %d kg/m³. The density gradient magnitude is %d kg/m⁴ and the pressure gradient magnitude is %s Pa/m, with angle %d degrees between them. Compute the magnitude of the baroclinic circulation-generation rate in m²/s².", fmt2(A), rho, gradRho, fmt2(gradP), thetaDeg)
	ex := fmt.Sprintf("Kelvin's theorem sources circulation through $d\\Gamma/dt = A|\\nabla\\rho\\times\\nabla p|/\\rho^2 = %s$ m²/s².", ans)
	return mkProblem(cid, "iv_kelvin_baroclinic_source", kp, q, ans, ex, meta("m²/s²", "L² T^-2", "positive generation magnitude", "material loop with gradient vectors", "inviscid flow with misaligned density and pressure gradients", "parallel gradients give zero baroclinic source"), map[string]string{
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
	q := fmt.Sprintf("An incompressible irrotational planar flow has velocity potential $\\phi = %s(x^2 - y^2) + %s x y$ with x and y in m and phi in m²/s. Compute the horizontal velocity component u at x = %s m and y = %s m.", fmt2(a), fmt2(b), fmt2(x), fmt2(y))
	ex := fmt.Sprintf("For a potential flow $u = \\partial\\phi/\\partial x = 2A x + B y = 2(%s)(%s) + (%s)(%s) = %s$ m/s.", fmt2(a), fmt2(x), fmt2(b), fmt2(y), ans)
	return mkProblem(cid, "iv_potential_laplace_velocity", kp, q, ans, ex, meta("m/s", "L T^-1", "signed horizontal velocity", "two-dimensional Cartesian potential plane", "incompressible irrotational flow satisfying Laplace's equation", "A = B = 0 gives zero velocity"), map[string]string{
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
	q := fmt.Sprintf("A potential flow superposes a uniform stream of %d m/s along x with a point source of strength %d m²/s at the origin. Compute the horizontal velocity component at x = %s m and y = %s m in m/s.", u, m, fmt2(x), fmt2(y))
	ex := fmt.Sprintf("The source adds velocity $m x/(2\\pi r^2)$, so $u = U + m x/(2\\pi r^2) = %s$ m/s.", ans)
	return mkProblem(cid, "iv_potential_source_superposition", kp, q, ans, ex, meta("m/s", "L T^-1", "signed horizontal velocity", "two-dimensional Cartesian potential plane excluding source origin", "superposition of uniform flow and irrotational source", "r -> infinity recovers u -> U"), map[string]string{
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
	q := fmt.Sprintf("Potential flow of uniform speed %d m/s passes a cylinder of radius %d cm. Compute the flow speed in m/s at radius %d cm and polar angle %d degrees.", u, rCm, rrCm, thetaDeg)
	ex := fmt.Sprintf("The radial and tangential components are $v_r = U(1-R^2/r^2)\\cos\\theta$ and $v_\\theta = -U(1+R^2/r^2)\\sin\\theta$, giving speed %s m/s.", ans)
	return mkProblem(cid, "iv_potential_cylinder_speed", kp, q, ans, ex, meta("m/s", "L T^-1", "positive speed magnitude", "polar coordinates outside cylinder", "incompressible irrotational flow past a circular cylinder", "r -> infinity gives speed U"), map[string]string{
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
	q := fmt.Sprintf("A complex potential is $W(z) = %d z + (%d/(2\\pi))\\ln z$ with z in m and W in m²/s. Compute the flow speed in m/s at z = %s + i(%s) m.", u, m, fmt2(x), fmt2(y))
	ex := fmt.Sprintf("The complex velocity is $dW/dz = U + m/(2\\pi z)$; taking its modulus at the stated point gives %s m/s.", ans)
	return mkProblem(cid, "iv_complex_uniform_source_speed", kp, q, ans, ex, meta("m/s", "L T^-1", "positive speed magnitude", "complex plane excluding logarithmic branch point", "analytic complex potential for uniform flow plus source", "r -> infinity gives speed U"), map[string]string{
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
	q := fmt.Sprintf("A complex potential is $W(z) = %s z^2 + %s z$ with z in m and W in m²/s. Compute the flow speed in m/s at z = %s + i(%s) m.", fmt2(a), fmt2(b), fmt2(x), fmt2(y))
	ex := fmt.Sprintf("Differentiating gives complex velocity $2Az + B$, so $u = 2Ax + B$ and $v = -2Ay$; the speed is %s m/s.", ans)
	return mkProblem(cid, "iv_complex_quadratic_speed", kp, q, ans, ex, meta("m/s", "L T^-1", "positive speed magnitude", "complex plane with Cartesian z", "analytic polynomial complex potential", "A = 0 gives uniform speed |B|"), map[string]string{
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
	q := fmt.Sprintf("The Joukowski map $z = \\zeta + a^2/\\zeta$ sends the circle $|\\zeta| = R$ to an ellipse. For $R = %d$ cm, $a = %d$ cm and $\\theta = %d$ degrees, compute the mapped y coordinate in m.", rCm, aCm, thetaDeg)
	ex := fmt.Sprintf("On $\\zeta = R e^{i\\theta}$ the imaginary part is $(R - a^2/R)\\sin\\theta = %s$ m.", ans)
	return mkProblem(cid, "iv_complex_joukowski_y", kp, q, ans, ex, meta("m", "L", "signed transverse coordinate", "complex zeta plane mapped to physical z plane", "conformal Joukowski map with circle |zeta| = R", "a = R collapses the circle to a flat plate"), map[string]string{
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
	q := fmt.Sprintf("Air of density %d kg/m³ flows at %d m/s past a two-dimensional wing with circulation %s m²/s. Compute the Kutta-Joukowski lift per unit span in N/m.", rho, u, fmt2(gamma))
	ex := fmt.Sprintf("The Kutta-Joukowski theorem gives $L' = \\rho U \\Gamma = %s$ N/m.", ans)
	return mkProblem(cid, "iv_kutta_lift_per_span", kp, q, ans, ex, meta("N/m", "M T^-2", "positive lift for positive circulation", "two-dimensional airfoil section", "steady incompressible inviscid flow with attached circulation", "gamma = 0 gives zero lift"), map[string]string{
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
	q := fmt.Sprintf("A circular cylinder of radius %d cm sits in a uniform stream of %d m/s at angle of attack %d degrees. The circulation is set so the rear stagnation point satisfies the Kutta condition. Using $\\Gamma = 4\\pi U R\\sin\\alpha$, compute the circulation in m²/s.", rCm, u, alphaDeg)
	ex := fmt.Sprintf("The Kutta condition on a rotating cylinder gives $\\Gamma = 4\\pi U R\\sin\\alpha = %s$ m²/s.", ans)
	return mkProblem(cid, "iv_kutta_cylinder_circulation", kp, q, ans, ex, meta("m²/s", "L² T^-1", "positive circulation for positive angle of attack", "polar cylinder surface with freestream angle alpha", "inviscid potential flow past a circular cylinder", "alpha = 0 gives zero circulation"), map[string]string{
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
	q := fmt.Sprintf("A thin airfoil of chord %s m is at %d degrees angle of attack in air of density %d kg/m³ flowing at %d m/s. Using the thin-airfoil lift coefficient $C_L = 2\\pi\\sin\\alpha$, compute the lift per unit span in N/m.", fmt2(c), alphaDeg, rho, u)
	ex := fmt.Sprintf("Lift per span is $L' = \\frac{1}{2}\\rho U^2 c C_L = \\pi\\rho U^2 c\\sin\\alpha = %s$ N/m.", ans)
	return mkProblem(cid, "iv_kutta_thin_airfoil_lift", kp, q, ans, ex, meta("N/m", "M T^-2", "positive lift for positive angle of attack", "two-dimensional thin airfoil section", "attached inviscid thin-airfoil flow at small incidence", "alpha = 0 gives zero lift"), map[string]string{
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
	q := fmt.Sprintf("A Newtonian fluid of density %d kg/m³ and viscosity %d mPa s has pressure gradient $dp/dx = %d$ Pa/m and velocity curvature $d^2u/dy^2 = %s$ 1/(m s). Compute the x acceleration in m/s² from the Navier-Stokes equation.", rho, muMPas, dpdx, fmt2(d2u))
	ex := fmt.Sprintf("The x-momentum equation gives $a_x = -(1/\\rho)dp/dx + (\\mu/\\rho)d^2u/dy^2 = %s$ m/s².", ans)
	return mkProblem(cid, "iv_navier_stokes_accel", kp, q, ans, ex, meta("m s^-2", "L T^-2", "positive along increasing x", "two-dimensional Cartesian shear flow", "incompressible Newtonian fluid with constant viscosity", "zero pressure gradient and curvature give zero acceleration"), map[string]string{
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
	q := fmt.Sprintf("A Newtonian fluid has dynamic viscosity %d mPa s and density %d kg/m³. Compute its kinematic viscosity in mm²/s.", muMPas, rho)
	ex := fmt.Sprintf("Kinematic viscosity is $\\nu = \\mu/\\rho = (%d\\times 10^{-3})/%d = %s$ mm²/s.", muMPas, rho, ans)
	return mkProblem(cid, "iv_navier_stokes_kinematic_viscosity", kp, q, ans, ex, meta("mm²/s", "L² T^-1", "positive kinematic viscosity", "material property at a point", "Newtonian fluid with constant density and viscosity", "mu -> 0 gives zero kinematic viscosity"), map[string]string{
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
	q := fmt.Sprintf("In simple shear a Newtonian fluid of density %d kg/m³ carries shear stress %d Pa at shear rate %d 1/s. Using $\\mu = \\tau/\\dot\\gamma$ and $\\nu = \\mu/\\rho$, compute the kinematic viscosity in mm²/s.", rho, tau, gamma)
	ex := fmt.Sprintf("The dynamic viscosity is $%s$ Pa s and $\\nu = \\mu/\\rho = %s$ mm²/s.", fmt4(float64(tau)/float64(gamma)), ans)
	return mkProblem(cid, "iv_navier_stokes_viscosity_from_shear", kp, q, ans, ex, meta("mm²/s", "L² T^-1", "positive kinematic viscosity", "simple shear material point", "Newtonian fluid in steady simple shear", "tau -> 0 gives zero viscosity"), map[string]string{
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
	q := fmt.Sprintf("Plane Couette flow of speed %s m/s occupies a gap of %d mm between parallel plates. Compute the fluid velocity in m/s at %d mm from the stationary plate.", fmt2(U), hMm, yMm)
	ex := fmt.Sprintf("The linear profile is $u(y) = U y/h = %s \\times %d/%d = %s$ m/s.", fmt2(U), yMm, hMm, ans)
	return mkProblem(cid, "iv_couette_plane_velocity", kp, q, ans, ex, meta("m/s", "L T^-1", "positive along moving plate", "one-dimensional transverse gap coordinate y", "steady laminar plane Couette flow with no pressure gradient", "y = h gives u = U"), map[string]string{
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
	q := fmt.Sprintf("A Newtonian liquid of viscosity %d mPa s is driven between parallel plates separated by %d mm by a pressure drop of %d kPa over %s m. Compute the maximum velocity in m/s for plane Poiseuille flow.", muMPas, hMm, dpKPa, fmt2(L))
	ex := fmt.Sprintf("The centreline velocity is $u_{max} = h^2\\Delta p/(8\\mu L) = %s$ m/s.", ans)
	return mkProblem(cid, "iv_poiseuille_plane_max_velocity", kp, q, ans, ex, meta("m/s", "L T^-1", "positive along pressure drop", "transverse coordinate between parallel plates", "fully developed laminar plane Poiseuille flow", "delta p = 0 gives zero velocity"), map[string]string{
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
	q := fmt.Sprintf("A circular pipe of diameter %d mm carries a Newtonian liquid of viscosity %d mPa s over a length of %s m under a pressure drop of %d kPa. Compute the Hagen-Poiseuille flow rate in mL/s.", dMm, muMPas, fmt2(L), dpKPa)
	ex := fmt.Sprintf("Hagen-Poiseuille flow gives $Q = \\pi R^4\\Delta p/(8\\mu L) = %s$ mL/s.", ans)
	return mkProblem(cid, "iv_poiseuille_pipe_flow_rate", kp, q, ans, ex, meta("mL/s", "L³ T^-1", "positive along pressure drop", "axisymmetric pipe coordinate r", "fully developed laminar Newtonian pipe flow", "diameter -> 0 gives vanishing flow rate"), map[string]string{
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
	q := fmt.Sprintf("A vortex tube aligned with the z axis has vorticity %d 1/s and sits in a velocity field with axial gradient $\\partial w/\\partial z = %s$ 1/s. Compute the vortex-stretching contribution $(\\omega\\cdot\\nabla)u$ in 1/s².", omega, fmt2(a))
	ex := fmt.Sprintf("For axial vorticity the stretching term is $\\omega_z\\,\\partial w/\\partial z = %s$ 1/s².", ans)
	return mkProblem(cid, "iv_vorticity_stretching", kp, q, ans, ex, meta("s^-2", "T^-2", "positive stretching amplifies vorticity", "vortex tube aligned with z axis", "inviscid or viscous incompressible flow with axial strain", "zero axial gradient gives zero stretching"), map[string]string{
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
	q := fmt.Sprintf("A vorticity mode $\\omega = \\omega_0\\sin(k y)$ decays by viscous diffusion in a fluid with kinematic viscosity %d mm²/s. For wavenumber %d 1/m, compute the percentage of initial vorticity remaining after %d ms.", nuMm2, k, tMs)
	ex := fmt.Sprintf("The decay factor is $\\exp(-\\nu k^2 t) = \\exp(-%s)$, leaving %s percent.", fmt3(exponent), ans)
	return mkProblem(cid, "iv_vorticity_viscous_decay", kp, q, ans, ex, meta("%", "1", "nonnegative remaining fraction", "one-dimensional Fourier mode in y", "linear vorticity diffusion with constant viscosity", "t -> infinity gives zero remaining vorticity"), map[string]string{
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
	q := fmt.Sprintf("A shear layer of thickness %d mm diffuses in a fluid with kinematic viscosity %d mm²/s. Estimate the viscous vorticity diffusion time $t = L^2/\\nu$ in s.", lMm, nuMm2)
	ex := fmt.Sprintf("Using consistent mm units, $t = L^2/\\nu = %d^2/%d = %s$ s.", lMm, nuMm2, ans)
	return mkProblem(cid, "iv_vorticity_diffusion_time", kp, q, ans, ex, meta("s", "T", "positive diffusion time", "one-dimensional shear layer thickness L", "viscous diffusion dominated by kinematic viscosity", "nu -> infinity gives zero diffusion time"), map[string]string{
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
	q := fmt.Sprintf("A sphere of radius %d mm moves at %d mm/s through a Newtonian liquid of viscosity %d mPa s. Compute the Stokes drag force in nN.", rMm, uMms, muMPas)
	ex := fmt.Sprintf("Stokes drag is $F = 6\\pi\\mu R U = %s$ nN using mm- and mPa s-consistent units.", ans)
	return mkProblem(cid, "iv_stokes_drag_sphere", kp, q, ans, ex, meta("nN", "M L T^-2", "positive drag opposite motion", "sphere in unbounded quiescent fluid", "Stokes creeping flow with Re << 1", "U = 0 gives zero drag"), map[string]string{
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
	q := fmt.Sprintf("A small sphere of radius %s mm has density excess %d kg/m³ relative to a liquid of viscosity %d mPa s. Using Stokes settling with $g = 9.81$ m/s², compute the terminal speed in mm/s.", fmt2(Rmm), deltaRho, muMPas)
	ex := fmt.Sprintf("Balancing weight minus buoyancy against Stokes drag gives $U = 2R^2(\\Delta\\rho)g/(9\\mu) = %s$ mm/s.", ans)
	return mkProblem(cid, "iv_stokes_terminal_settling", kp, q, ans, ex, meta("mm/s", "L T^-1", "positive downward settling", "vertical settling of a small sphere", "creeping flow around a rigid sphere at low Reynolds number", "zero density excess gives zero settling speed"), map[string]string{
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
	q := fmt.Sprintf("Stokes flow of speed %d mm/s passes a sphere of radius %d mm. Compute the radial velocity component in mm/s at r = %d mm and polar angle %d degrees from the upstream axis.", uMms, rMm, rrMm, thetaDeg)
	ex := fmt.Sprintf("The Stokes radial velocity is $u_r = U\\cos\\theta[1 - \\frac{3R}{2r} + \\frac{R^3}{2r^3}] = %s$ mm/s.", ans)
	return mkProblem(cid, "iv_stokes_sphere_radial", kp, q, ans, ex, meta("mm/s", "L T^-1", "positive radially outward", "spherical polar coordinates around sphere", "axisymmetric Stokes flow past a rigid sphere", "r -> infinity makes radial velocity approach U cos theta"), map[string]string{
		"U_mms":     strconv.Itoa(uMms),
		"R_mm":      strconv.Itoa(rMm),
		"r_mm":      strconv.Itoa(rrMm),
		"theta_deg": strconv.Itoa(thetaDeg),
	})
}
