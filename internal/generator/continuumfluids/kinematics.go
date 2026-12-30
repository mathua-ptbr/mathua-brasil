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
	q := fmt.Sprintf("A gas with molecular diameter %s nm is at %d K and %d kPa. Using $\\lambda = k_B T / (\\sqrt{2}\\pi d^2 p)$, compute its mean free path in nm. Round to two decimal places.", dStr, tK, pKPa)
	ex := fmt.Sprintf("With $d = %s\\times 10^{-9}\\text{ m}$ and $p = %d\\times 10^3\\text{ Pa}$, the kinetic-theory mean free path evaluates to %s nm.", dStr, pKPa, ans)
	return mkProblem(cid, "kin_continuum_mean_free_path", kp, q, ans, ex, meta("nm", "L", "positive path length", "homogeneous gas at rest", "dilute equilibrium gas with d << mean spacing", "p -> infinity gives lambda -> 0"), map[string]string{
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
	q := fmt.Sprintf("A rarefied gas has a mean free path of %d nm and flows past a micro-device of characteristic length %d micrometers. Compute the Knudsen number. Round to four decimal places.", lambdaNm, lengthUm)
	ex := fmt.Sprintf("Convert both lengths to metres, so $Kn = \\lambda / L = (%d\\times 10^{-9}) / (%d\\times 10^{-6}) = %s$.", lambdaNm, lengthUm, ans)
	return mkProblem(cid, "kin_continuum_knudsen", kp, q, ans, ex, meta("1", "dimensionless", "positive Knudsen number", "gas-surface length scale", "Kn < 0.1 continuum to slip regime", "L -> infinity gives Kn -> 0 continuum limit"), map[string]string{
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
	q := fmt.Sprintf("A gas with molecular diameter %s nm is at %d K near a surface of length %d mm. Compute the pressure in Pa at which the Knudsen number reaches %s. Round to two decimal places.", dStr, tK, lMm, knStr)
	ex := fmt.Sprintf("Rearrange the mean-free-path relation to get $p = k_B T / (\\sqrt{2}\\pi d^2 Kn L)$, which evaluates to %s Pa at $Kn = %s$.", ans, knStr)
	return mkProblem(cid, "kin_continuum_breakdown_pressure", kp, q, ans, ex, meta("Pa", "M L^-1 T^-2", "positive absolute pressure", "gas-surface length scale", "continuum breakdown at prescribed Kn", "Kn -> 0 gives p -> infinity"), map[string]string{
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
	q := fmt.Sprintf("A particle starts at position %s m in a one-dimensional velocity field $u(x) = %d + %s x$ with x in m and u in m/s. Compute its Lagrangian position at t = %s s.", fmt2(x0), u0, fmt2(c), fmt2(t))
	ex := fmt.Sprintf("Solving $dx/dt = U_0 + c x$ with $x(0) = x_0$ gives $x(t) = (x_0 + U_0/c)e^{ct} - U_0/c$, which yields %s m.", ans)
	return mkProblem(cid, "kin_lagrangian_linear_path", kp, q, ans, ex, meta("m", "L", "positive downstream displacement", "one-dimensional material coordinate", "steady linear velocity field with constant stretch rate", "c -> 0 recovers x = x0 + U0 t"), map[string]string{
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
	q := fmt.Sprintf("A steady Eulerian velocity field is $u(x) = %s x + %d$ with x in m and u in m/s. Compute the fluid velocity at x = %s m.", fmt2(a), b, fmt2(x))
	ex := fmt.Sprintf("Evaluate the Eulerian field directly at the stated point: $u(%s) = %s \\times %s + %d = %s$ m/s.", fmt2(x), fmt2(a), fmt2(x), b, ans)
	return mkProblem(cid, "kin_eulerian_field_value", kp, q, ans, ex, meta("m/s", "L T^-1", "positive along x", "one-dimensional Eulerian x coordinate", "steady smooth velocity field", "x -> 0 gives u -> b"), map[string]string{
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
	q := fmt.Sprintf("A one-dimensional deformation maps material labels by $x(X,t) = X(1 + c t)$ with $c = %s$ 1/s at time t = %s s. Compute the Eulerian velocity at position x = %s m.", fmt2(c), fmt2(t), fmt2(x))
	ex := fmt.Sprintf("Material velocity is $u = cX = c x / (1 + c t) = %s \\times %s / (1 + %s \\times %s)$, which equals %s m/s.", fmt2(c), fmt2(x), fmt2(c), fmt2(t), ans)
	return mkProblem(cid, "kin_lagrangian_eulerian_map", kp, q, ans, ex, meta("m/s", "L T^-1", "positive along x", "material label X and spatial coordinate x", "homogeneous affine stretch with c t > -1", "t -> 0 gives u -> c x"), map[string]string{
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
	q := fmt.Sprintf("A concentration field is $c(x,t) = %d x + %d t$ in kg/m³ with x in m and t in s. The fluid moves uniformly at %d m/s along x. Compute the material derivative Dc/Dt in kg/(m³ s).", a, b, u)
	ex := fmt.Sprintf("For a scalar field the material derivative is $Dc/Dt = \\partial c/\\partial t + u\\,\\partial c/\\partial x = %d + (%d)(%d) = %s$ kg/(m³ s).", b, u, a, ans)
	return mkProblem(cid, "kin_material_scalar", kp, q, ans, ex, meta("kg m^-3 s^-1", "M L^-3 T^-1", "positive rate of concentration increase", "one-dimensional Eulerian coordinates", "smooth scalar field with uniform advecting velocity", "u -> 0 leaves local rate B"), map[string]string{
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
	q := fmt.Sprintf("A steady one-dimensional velocity field is $u(x) = %s x + %d$ with u in m/s and x in m. Compute the material derivative of velocity at x = %s m, that is, the convective acceleration in m/s².", fmt2(a), b, fmt2(x))
	ex := fmt.Sprintf("The convective acceleration is $u\\,du/dx = (%s \\times %s + %d)(%s) = %s$ m/s².", fmt2(a), fmt2(x), b, fmt2(a), ans)
	return mkProblem(cid, "kin_convective_acceleration", kp, q, ans, ex, meta("m s^-2", "L T^-2", "positive along increasing x", "one-dimensional Eulerian coordinate", "steady smooth velocity field", "a -> 0 gives zero convective acceleration"), map[string]string{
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
	q := fmt.Sprintf("An incompressible planar stagnation flow has velocity $u = (%s x,\\, -%s y)$ with x and y in m and u in m/s. Compute the magnitude of the material derivative of velocity at x = %s m and y = %s m.", fmt2(a), fmt2(a), fmt2(x), fmt2(y))
	ex := fmt.Sprintf("Each component satisfies $Du_x/Dt = a^2 x$ and $Du_y/Dt = a^2 y$, so the acceleration magnitude is $a^2\\sqrt{x^2+y^2} = %s$ m/s².", ans)
	return mkProblem(cid, "kin_material_stagnation_accel", kp, q, ans, ex, meta("m s^-2", "L T^-2", "magnitude of acceleration", "two-dimensional Cartesian Eulerian frame", "linear incompressible stagnation flow", "x = y = 0 gives zero acceleration"), map[string]string{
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
	q := fmt.Sprintf("A steady two-dimensional flow has velocity components $u = %d$ m/s and $v = %s x + %s$ m/s with x in m. Compute the y coordinate in m at x = %s m of the streamline that passes through y = %s m at x = 0.", u, fmt2(a), fmt2(b), fmt2(x), fmt2(y0))
	ex := fmt.Sprintf("Integrate $dy/dx = v/u = (%s x + %s)/%d$ from the starting point to obtain $y = %s + %s x^2/(2U) + %s x/U = %s$ m.", fmt2(a), fmt2(b), u, fmt2(y0), fmt2(a), fmt2(b), ans)
	return mkProblem(cid, "kin_streamline_quadratic", kp, q, ans, ex, meta("m", "L", "positive upward transverse coordinate", "two-dimensional steady Eulerian field", "steady planar flow with nonzero u", "a = b = 0 gives a horizontal streamline"), map[string]string{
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
	q := fmt.Sprintf("A particle starts at the origin in an unsteady flow with $u = %d$ m/s and $v = %d\\cos(%s t)$ m/s, where t is in s. Compute the distance in m from the origin along its pathline at t = %s s.", u, v, fmt2(omega), fmt2(t))
	ex := fmt.Sprintf("Integrating the velocity components along the pathline gives $x = Ut = %s$ m and $y = (V/\\omega)\\sin(\\omega t) = %s$ m, so the distance is %s m.", fmt2(x), fmt2(y), ans)
	return mkProblem(cid, "kin_pathline_unsteady", kp, q, ans, ex, meta("m", "L", "positive Euclidean distance", "two-dimensional unsteady pathline", "spatially uniform oscillatory velocity", "t -> 0 gives distance -> 0"), map[string]string{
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
	q := fmt.Sprintf("In a steady uniform flow $u = %d$ m/s and $v = %d$ m/s, dye is released continuously at the origin from t = 0. Compute the distance in m from the origin of the dye parcel released at t = %d s, observed at t = %d s.", u, v, tau, t)
	ex := fmt.Sprintf("A parcel released at time $\\tau$ has travelled for $t - \\tau = %d$ s, so its distance is $\\sqrt{U^2+V^2}(t-\\tau) = %s$ m.", dt, ans)
	return mkProblem(cid, "kin_streakline_distance", kp, q, ans, ex, meta("m", "L", "positive downstream distance", "two-dimensional steady uniform flow", "steady flow with continuous point release", "tau = t gives zero streakline length"), map[string]string{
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
	q := fmt.Sprintf("A homogeneous planar deformation has deformation gradient $F = [[%s, %s], [0, %s]]$. Compute the stretch of a material line whose initial unit direction makes %d degrees with the x axis.", fmt2(a), fmt2(b), fmt2(d), thetaDeg)
	ex := fmt.Sprintf("Apply $F$ to $n = (\\cos\\theta, \\sin\\theta)$ and take the norm: $|Fn| = \\sqrt{(%s\\cos\\theta + %s\\sin\\theta)^2 + (%s\\sin\\theta)^2} = %s$.", fmt2(a), fmt2(b), fmt2(d), ans)
	return mkProblem(cid, "kin_deformation_line_stretch", kp, q, ans, ex, meta("1", "dimensionless", "positive stretch ratio", "two-dimensional Cartesian material frame", "homogeneous linear deformation with det F > 0", "F = I gives unit stretch"), map[string]string{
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
	q := fmt.Sprintf("A homogeneous planar deformation has deformation gradient $F = [[%s, %s], [%s, %s]]$. Compute its Jacobian determinant, the local volume ratio J.", fmt2(a), fmt2(b), fmt2(c), fmt2(d))
	ex := fmt.Sprintf("The Jacobian is $J = \\det F = (%s)(%s) - (%s)(%s) = %s$, so local area expands by this factor.", fmt2(a), fmt2(d), fmt2(b), fmt2(c), ans)
	return mkProblem(cid, "kin_deformation_jacobian", kp, q, ans, ex, meta("1", "dimensionless", "positive area ratio", "two-dimensional Cartesian material frame", "homogeneous planar deformation with positive det F", "det F = 1 is isochoric area-preserving motion"), map[string]string{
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
	q := fmt.Sprintf("A planar deformation has deformation gradient $F = [[%s, %s], [%s, %s]]$. Compute the off-diagonal component $C_{12}$ of the Cauchy-Green right stretch tensor $C = F^T F$.", fmt2(a), fmt2(b), fmt2(c), fmt2(d))
	ex := fmt.Sprintf("Multiplying $F^T F$ gives $C_{12} = (%s)(%s) + (%s)(%s) = %s$.", fmt2(a), fmt2(b), fmt2(c), fmt2(d), ans)
	return mkProblem(cid, "kin_deformation_cauchy_green", kp, q, ans, ex, meta("1", "dimensionless", "signed tensor component", "two-dimensional Cartesian material frame", "finite homogeneous deformation", "rigid rotation gives C = I"), map[string]string{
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
	q := fmt.Sprintf("A small displacement field has gradients $u_x = %s x + %s y$ and $u_y = %s x + %s y$. Compute the infinitesimal strain component $\\varepsilon_{xy}$.", fmt2(a), fmt2(b), fmt2(c), fmt2(d))
	ex := fmt.Sprintf("The symmetric strain tensor has off-diagonal component $\\varepsilon_{xy} = (\\partial u_x/\\partial y + \\partial u_y/\\partial x)/2 = (%s + %s)/2 = %s$.", fmt2(b), fmt2(c), ans)
	return mkProblem(cid, "kin_strain_infinitesimal_shear", kp, q, ans, ex, meta("1", "dimensionless", "signed strain component", "two-dimensional Cartesian displacement field", "small-gradient linearized kinematics", "b = -c gives zero symmetric shear"), map[string]string{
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
	q := fmt.Sprintf("A one-dimensional deformation is $x(X) = (1 + %s)X + %s X^2$ with X in m. Compute the Green-Lagrange strain $E = (F^2 - 1)/2$ at X = %s m.", fmt2(s), fmt2(a), fmt2(X))
	ex := fmt.Sprintf("Here $F = dx/dX = 1 + %s + 2(%s)(%s) = %s$, so $E = (F^2 - 1)/2 = %s$.", fmt2(s), fmt2(a), fmt2(X), fmt3(F), ans)
	return mkProblem(cid, "kin_strain_green_lagrange", kp, q, ans, ex, meta("1", "dimensionless", "positive extensional strain", "one-dimensional material coordinate X", "finite strain with monotonically increasing x(X)", "a = 0 reduces to uniform engineering strain s"), map[string]string{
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
	q := fmt.Sprintf("A plane strain state has tensor $\\varepsilon = [[%s, %s], [%s, %s]]$. Compute its largest principal strain.", fmt2(a), fmt2(c), fmt2(c), fmt2(b))
	ex := fmt.Sprintf("For a symmetric two-dimensional tensor the eigenvalues are $(a+b)/2 \\pm \\sqrt{((a-b)/2)^2 + c^2}$, so the largest principal strain is %s.", ans)
	return mkProblem(cid, "kin_strain_principal_max", kp, q, ans, ex, meta("1", "dimensionless", "largest algebraic principal strain", "two-dimensional principal strain plane", "symmetric infinitesimal strain tensor", "c = 0 gives the larger diagonal entry"), map[string]string{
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
	q := fmt.Sprintf("A velocity gradient tensor has components $\\partial u_i/\\partial x_j$ given by the matrix $[[%s, %s], [%s, %s]]$ in 1/s. Compute the rate-of-strain component $D_{xy}$.", fmt2(a), fmt2(b), fmt2(c), fmt2(d))
	ex := fmt.Sprintf("By definition $D = (L + L^T)/2$, so $D_{xy} = (%s + %s)/2 = %s$ 1/s.", fmt2(b), fmt2(c), ans)
	return mkProblem(cid, "kin_rate_strain_component", kp, q, ans, ex, meta("s^-1", "T^-1", "signed shear rate", "two-dimensional Cartesian velocity gradient", "smooth incompressible or compressible velocity field", "b = -c gives zero pure shear rate"), map[string]string{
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
	q := fmt.Sprintf("A fluid element has velocity gradient matrix $[[%s, %s], [%s, %s]]$ in 1/s. Compute the spin tensor component $\\Omega_{xy}$ in 1/s.", fmt2(a), fmt2(b), fmt2(c), fmt2(d))
	ex := fmt.Sprintf("The spin tensor is the antisymmetric part $\\Omega = (L - L^T)/2$, giving $\\Omega_{xy} = (%s - %s)/2 = %s$ 1/s.", fmt2(b), fmt2(c), ans)
	return mkProblem(cid, "kin_spin_tensor_component", kp, q, ans, ex, meta("s^-1", "T^-1", "signed rotation rate", "two-dimensional Cartesian velocity gradient", "rigid-body spin plus irrotational strain", "b = c gives zero spin"), map[string]string{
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
	q := fmt.Sprintf("A three-dimensional straining flow has diagonal rate-of-strain tensor $D = \\operatorname{diag}(%s, %s, %s)$ in 1/s. Compute the Frobenius norm $\\sqrt{D:D}$ in 1/s.", fmt2(a), fmt2(b), fmt2(c))
	ex := fmt.Sprintf("For a diagonal tensor $D:D = a^2 + b^2 + c^2$, so the norm is $\\sqrt{%s^2 + %s^2 + %s^2} = %s$ 1/s.", fmt2(a), fmt2(b), fmt2(c), ans)
	return mkProblem(cid, "kin_rate_strain_norm", kp, q, ans, ex, meta("s^-1", "T^-1", "positive strain-rate magnitude", "three-dimensional principal strain axes", "symmetric rate-of-strain tensor", "zero components reduce to remaining uniaxial rate"), map[string]string{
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
	q := fmt.Sprintf("A planar velocity field has $u = %s x + %s y$ and $v = %s x + %s y$ in m/s. Compute the z-component of vorticity in 1/s.", fmt2(a), fmt2(b), fmt2(c), fmt2(d))
	ex := fmt.Sprintf("Vorticity is $\\omega_z = \\partial v/\\partial x - \\partial u/\\partial y = %s - %s = %s$ 1/s.", fmt2(c), fmt2(b), ans)
	return mkProblem(cid, "kin_vorticity_planar_linear", kp, q, ans, ex, meta("s^-1", "T^-1", "signed counterclockwise vorticity", "two-dimensional Cartesian coordinates", "smooth planar velocity gradient", "c = b gives irrotational flow"), map[string]string{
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
	q := fmt.Sprintf("An axisymmetric planar swirl has tangential velocity $v_\\theta = %s r^{%d} + %s r^{%d}$ with r in m and v in m/s. Compute the vorticity magnitude at r = %s m in 1/s.", fmt2(a), n, fmt2(b), m, fmt2(r))
	ex := fmt.Sprintf("In polar coordinates $\\omega_z = (1/r)\\,d(r v_\\theta)/dr$, so each power contributes $(k+1)a_k r^{k-1}$ and the value here is %s 1/s.", ans)
	return mkProblem(cid, "kin_vorticity_polar_power", kp, q, ans, ex, meta("s^-1", "T^-1", "signed axial vorticity", "polar coordinates r and theta", "smooth axisymmetric swirl away from r = 0", "n = -1 gives potential vortex with zero vorticity"), map[string]string{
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
	q := fmt.Sprintf("A three-dimensional velocity field has $u = %s y$, $v = %s z$ and $w = %s x$ in m/s. Compute the magnitude of its vorticity vector in 1/s.", fmt2(a), fmt2(b), fmt2(c))
	ex := fmt.Sprintf("The curl is $(-b, -c, -a)$, so the vorticity magnitude is $\\sqrt{a^2 + b^2 + c^2} = %s$ 1/s.", ans)
	return mkProblem(cid, "kin_vorticity_3d_field", kp, q, ans, ex, meta("s^-1", "T^-1", "positive vorticity magnitude", "three-dimensional Cartesian coordinates", "smooth linear three-dimensional velocity field", "all zero constants give irrotational rest"), map[string]string{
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
	q := fmt.Sprintf("A planar flow has tangential speed $v_\\theta = %s r + %s/r$ with r in m and v in m/s. Compute the circulation around the circle r = %s m in m²/s.", fmt2(a), fmt2(b), fmt2(r))
	ex := fmt.Sprintf("Circulation is $\\Gamma = \\oint v_\\theta\\,ds = 2\\pi r v_\\theta = 2\\pi(a r^2 + b) = %s$ m²/s.", ans)
	return mkProblem(cid, "kin_circulation_polar_circle", kp, q, ans, ex, meta("m² s^-1", "L² T^-1", "positive counterclockwise circulation", "polar circle centered at origin", "single-valued velocity around a circular loop", "b = 0 gives rigid-body rotation circulation"), map[string]string{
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
	q := fmt.Sprintf("A planar flow has vorticity $\\omega_z = %s + %s r^2$ in 1/s with r in m. Use Stokes' theorem to compute the circulation in m²/s around the circle r = %s m.", fmt2(a), fmt2(b), fmt2(R))
	ex := fmt.Sprintf("Integrating vorticity over the disk gives $\\Gamma = \\int_0^R (a + b r^2)2\\pi r\\,dr = \\pi a R^2 + (\\pi/2) b R^4 = %s$ m²/s.", ans)
	return mkProblem(cid, "kin_circulation_stokes_disk", kp, q, ans, ex, meta("m² s^-1", "L² T^-1", "positive counterclockwise circulation", "polar disk centered at origin", "smooth vorticity field inside the loop", "b = 0 gives uniform vorticity pi a R²"), map[string]string{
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
	q := fmt.Sprintf("A planar velocity field has $u = %s y$ and $v = %s x$ in m/s. Compute the circulation in m²/s around a rectangle of width %s m and height %s m aligned with the axes.", fmt2(a), fmt2(b), fmt2(w), fmt2(h))
	ex := fmt.Sprintf("The vorticity is $\\omega_z = b - a = %s$ 1/s, so Stokes' theorem gives $\\Gamma = \\omega_z W H = %s$ m²/s.", fmt3(b-a), ans)
	return mkProblem(cid, "kin_circulation_rectangle_shear", kp, q, ans, ex, meta("m² s^-1", "L² T^-1", "positive counterclockwise circulation", "axis-aligned rectangular loop", "linear planar shear field", "b = a gives irrotational strain and zero circulation"), map[string]string{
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
	q := fmt.Sprintf("An incompressible planar flow has stream function $\\psi = %s x y + %s y^2$ with x and y in m and psi in m²/s. Compute the horizontal velocity component u at x = %s m and y = %s m.", fmt2(a), fmt2(b), fmt2(x), fmt2(y))
	ex := fmt.Sprintf("By definition $u = \\partial\\psi/\\partial y = a x + 2 b y = %s x + 2(%s)y$, which at the stated point gives %s m/s.", fmt2(a), fmt2(b), ans)
	return mkProblem(cid, "kin_stream_function_velocity", kp, q, ans, ex, meta("m/s", "L T^-1", "signed horizontal velocity", "two-dimensional Cartesian coordinates", "incompressible planar flow with smooth psi", "b = 0 gives u = a x independent of y"), map[string]string{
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
	q := fmt.Sprintf("A planar incompressible flow has stream function $\\psi = %d y + %s y^2$ in m²/s with y in m. Compute the volume flow rate per unit depth in m²/s between the streamlines y = %s m and y = %s m.", a, fmt2(b), fmt2(y1), fmt2(y2))
	ex := fmt.Sprintf("For a stream function the flow rate per depth is $|\\psi(y_2) - \\psi(y_1)|$, which evaluates to %s m²/s.", ans)
	return mkProblem(cid, "kin_stream_function_flow_rate", kp, q, ans, ex, meta("m² s^-1", "L² T^-1", "positive flow rate magnitude", "two-dimensional Cartesian stream-function plane", "incompressible planar flow", "y2 -> y1 gives zero flow rate"), map[string]string{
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
	q := fmt.Sprintf("A polar stream function is $\\psi = %d r\\sin\\theta + (%d/(2\\pi))\\theta$ with r in m and psi in m²/s. Compute the radial velocity component in m/s at r = %s m and theta = %d degrees.", u, m, fmt2(r), thetaDeg)
	ex := fmt.Sprintf("Radial velocity is $v_r = (1/r)\\partial\\psi/\\partial\\theta = U\\cos\\theta + m/(2\\pi r)$, which evaluates to %s m/s.", ans)
	return mkProblem(cid, "kin_stream_function_polar_source", kp, q, ans, ex, meta("m/s", "L T^-1", "radially outward positive", "polar coordinates r and theta", "superposition of uniform stream and point source", "r -> infinity makes radial velocity approach U cos theta"), map[string]string{
		"U_ms":      strconv.Itoa(u),
		"m_m2_s":    strconv.Itoa(m),
		"r_m":       fmt2(r),
		"theta_deg": strconv.Itoa(thetaDeg),
	})
}
