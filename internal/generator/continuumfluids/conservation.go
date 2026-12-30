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
	q := fmt.Sprintf("Steady water with density %d kg/m³ enters a control volume at %d L/s with specific enthalpy %d kJ/kg and leaves with specific enthalpy %d kJ/kg. Using the Reynolds transport theorem for energy, compute the net rate of enthalpy change stored in the control volume in kW.", rho, qLs, hIn, hOut)
	ex := fmt.Sprintf("For a steady control volume the transport rate is $\\dot H = \\rho Q (h_{in} - h_{out}) = %d \\times %s \\times (%d - %d) = %s$ kW.", rho, fmt3(float64(qLs)/1000.0), hIn, hOut, ans)
	return mkProblem(cid, "cons_rtt_scalar_enthalpy", kp, q, ans, ex, meta("kW", "M L² T^-3", "positive net energy inflow", "fixed control volume", "steady incompressible flow with uniform inlet and outlet states", "equal inlet and outlet enthalpy gives zero net transport"), map[string]string{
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
	q := fmt.Sprintf("An incompressible liquid of density %d kg/m³ enters a rigid control volume at %d L/s and leaves at %d L/s. Compute the rate of change of mass inside the control volume in kg/s.", rho, qIn, qOut)
	ex := fmt.Sprintf("The control-volume mass balance gives $dm/dt = \\rho(Q_{in} - Q_{out}) = %d \\times (%s - %s) = %s$ kg/s.", rho, fmt3(float64(qIn)/1000.0), fmt3(float64(qOut)/1000.0), ans)
	return mkProblem(cid, "cons_rtt_mass_imbalance", kp, q, ans, ex, meta("kg/s", "M T^-1", "positive mass accumulation", "fixed control volume", "incompressible liquid with uniform density", "equal inlet and outlet flow rates give steady mass"), map[string]string{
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
	q := fmt.Sprintf("A uniform flow of speed %s m/s crosses a flat surface of area %s m². The velocity makes %d degrees with the outward normal of the surface. Compute the volumetric flux through the surface in m³/s.", fmt2(U), fmt2(A), thetaDeg)
	ex := fmt.Sprintf("The flux integral is $Q = \\int \\mathbf{u}\\cdot\\mathbf{n}\\,dA = U A \\cos\\theta = %s \\times %s \\times \\cos(%d^\\circ) = %s$ m³/s.", fmt2(U), fmt2(A), thetaDeg, ans)
	return mkProblem(cid, "cons_rtt_inclined_flux", kp, q, ans, ex, meta("m³/s", "L³ T^-1", "positive outward flux", "planar surface with outward unit normal", "uniform velocity across a flat surface", "theta = 90 degrees gives grazing zero flux"), map[string]string{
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
	q := fmt.Sprintf("Water flows steadily through a pipe whose diameter contracts from %d mm to %d mm. The inlet speed is %s m/s. Compute the outlet speed in m/s.", d1Mm, d2Mm, fmt2(v1))
	ex := fmt.Sprintf("Mass conservation for incompressible flow gives $A_1 v_1 = A_2 v_2$, so $v_2 = v_1(d_1/d_2)^2 = %s \\times (%d/%d)^2 = %s$ m/s.", fmt2(v1), d1Mm, d2Mm, ans)
	return mkProblem(cid, "cons_continuity_pipe_area", kp, q, ans, ex, meta("m/s", "L T^-1", "positive downstream speed", "one-dimensional pipe streamtube", "steady incompressible flow with uniform sections", "d1 = d2 gives v2 = v1"), map[string]string{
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
	q := fmt.Sprintf("A compressible velocity field has components $u = %s x$, $v = %s y$ and $w = %s z$ in m/s. Compute its volume dilation rate $\\nabla\\cdot\\mathbf{u}$ in 1/s.", fmt2(a), fmt2(b), fmt2(c))
	ex := fmt.Sprintf("The divergence of a diagonal linear field is $a + b + c = %s + %s + %s = %s$ 1/s.", fmt2(a), fmt2(b), fmt2(c), ans)
	return mkProblem(cid, "cons_continuity_divergence", kp, q, ans, ex, meta("s^-1", "T^-1", "positive expansion rate", "three-dimensional Cartesian coordinates", "smooth linear velocity field", "a + b + c = 0 gives incompressible motion"), map[string]string{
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
	q := fmt.Sprintf("A well-mixed tank of volume %d m³ receives %s kg/s of fluid and discharges %s kg/s. Assuming uniform density inside the tank, compute the rate of change of density in kg/(m³ s).", volM3, fmt2(mIn), fmt2(mOut))
	ex := fmt.Sprintf("Mass conservation for the tank gives $d\\rho/dt = (\\dot m_{in} - \\dot m_{out})/V = (%s - %s)/%d = %s$ kg/(m³ s).", fmt2(mIn), fmt2(mOut), volM3, ans)
	return mkProblem(cid, "cons_continuity_tank_density", kp, q, ans, ex, meta("kg m^-3 s^-1", "M L^-3 T^-1", "positive density accumulation", "well-mixed control volume", "uniform density tank with prescribed mass flows", "equal inlet and outlet mass rates give constant density"), map[string]string{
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
	q := fmt.Sprintf("A plane stress state has Cartesian components $\\sigma_{xx} = %d$ MPa, $\\sigma_{yy} = %d$ MPa and $\\sigma_{xy} = %d$ MPa. Compute the magnitude of the traction vector on a plane whose unit normal makes %d degrees with the x axis, in MPa.", a, d, b, thetaDeg)
	ex := fmt.Sprintf("With $\\mathbf{t} = \\sigma\\mathbf{n}$ the components are $(%d\\cos\\theta + %d\\sin\\theta,\\, %d\\cos\\theta + %d\\sin\\theta)$, whose magnitude is %s MPa.", a, b, b, d, ans)
	return mkProblem(cid, "cons_cauchy_traction_magnitude", kp, q, ans, ex, meta("MPa", "M L^-1 T^-2", "tension positive in stress tensor", "two-dimensional plane with rotated unit normal", "symmetric Cauchy stress tensor", "principal plane normals give principal traction magnitudes"), map[string]string{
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
	q := fmt.Sprintf("A plane stress state has $\\sigma_{xx} = %d$ MPa, $\\sigma_{yy} = %d$ MPa and $\\sigma_{xy} = %d$ MPa. Compute the normal traction component $\\sigma_n = \\mathbf{t}\\cdot\\mathbf{n}$ on a plane with unit normal at %d degrees to the x axis, in MPa.", a, d, b, thetaDeg)
	ex := fmt.Sprintf("Projecting the traction onto the normal gives $\\sigma_n = \\sigma_{xx}\\cos^2\\theta + 2\\sigma_{xy}\\sin\\theta\\cos\\theta + \\sigma_{yy}\\sin^2\\theta = %s$ MPa.", ans)
	return mkProblem(cid, "cons_cauchy_normal_traction", kp, q, ans, ex, meta("MPa", "M L^-1 T^-2", "tension positive", "plane stress with rotated normal", "symmetric Cauchy stress tensor", "theta = 0 and 90 degrees recover diagonal stresses"), map[string]string{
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
	q := fmt.Sprintf("A fluid element has diagonal Cauchy stress components $\\sigma_{xx} = %d$ kPa, $\\sigma_{yy} = %d$ kPa and $\\sigma_{zz} = %d$ kPa with zero shear components. Compute the mechanical pressure $p = -\\operatorname{tr}(\\sigma)/3$ in kPa.", a, b, c)
	ex := fmt.Sprintf("The trace is $%d + %d + %d = %d$ kPa, so the mechanical pressure is %s kPa.", a, b, c, a+b+c, ans)
	return mkProblem(cid, "cons_cauchy_hydrostatic_pressure", kp, q, ans, ex, meta("kPa", "M L^-1 T^-2", "compression positive pressure", "three-dimensional principal stress axes", "symmetric stress with zero shear", "isotropic compression sigma = -p I gives p"), map[string]string{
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
	q := fmt.Sprintf("A one-dimensional fluid of density %d kg/m³ has a body acceleration of %d m/s² and a pressure gradient $dp/dx = %d$ Pa/m. Using the Cauchy momentum equation, compute the fluid acceleration in m/s².", rho, body, dpdx)
	ex := fmt.Sprintf("From $\\rho a = -dp/dx + \\rho b$ we get $a = b - (1/\\rho)dp/dx = %d - (%d)/%d = %s$ m/s².", body, dpdx, rho, ans)
	return mkProblem(cid, "cons_cauchy_momentum_accel", kp, q, ans, ex, meta("m s^-2", "L T^-2", "positive along increasing x", "one-dimensional Cartesian direction", "smooth inviscid or viscous fluid element under body force", "dp/dx = rho b gives zero acceleration"), map[string]string{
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
	q := fmt.Sprintf("A steady water jet of density %d kg/m³ and flow rate %d L/s enters a nozzle at %s m/s and leaves at %s m/s. Compute the resultant force exerted by the fluid on the nozzle in N along the flow direction.", rho, qLs, fmt2(v1), fmt2(v2))
	ex := fmt.Sprintf("The momentum balance gives $F = \\rho Q (v_2 - v_1) = %d \\times %s \\times (%s - %s) = %s$ N.", rho, fmt3(float64(qLs)/1000.0), fmt2(v2), fmt2(v1), ans)
	return mkProblem(cid, "cons_cauchy_momentum_jet_force", kp, q, ans, ex, meta("N", "M L T^-2", "positive along outlet velocity", "one-dimensional control volume", "steady incompressible jet with negligible wall shear", "v2 = v1 gives zero force"), map[string]string{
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
	q := fmt.Sprintf("A liquid of density %d kg/m³ flows through a horizontal pipe of length %s m under a pressure drop of %d kPa. Compute the pressure-gradient acceleration in m/s².", rho, fmt2(L), dpKPa)
	ex := fmt.Sprintf("The axial momentum balance gives $a = \\Delta p/(\\rho L) = (%d\\times 10^3)/(%d \\times %s) = %s$ m/s².", dpKPa, rho, fmt2(L), ans)
	return mkProblem(cid, "cons_cauchy_momentum_pipe_accel", kp, q, ans, ex, meta("m s^-2", "L T^-2", "positive along pressure drop", "one-dimensional horizontal conduit", "uniform pressure gradient and constant density", "L -> infinity gives a -> 0"), map[string]string{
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
	q := fmt.Sprintf("A solid cylindrical disk of fluid has density %d kg/m³, radius %d cm and thickness %d mm. Compute the torque in N m required to give it an angular acceleration of %s rad/s² about its axis.", rho, rCm, hMm, fmt2(alpha))
	ex := fmt.Sprintf("The moment of inertia is $I = \\frac{1}{2}\\rho\\pi R^4 h$, so $T = I\\alpha = %s$ N m.", ans)
	return mkProblem(cid, "cons_angular_disk_torque", kp, q, ans, ex, meta("N m", "M L² T^-2", "positive torque along spin axis", "axisymmetric cylindrical coordinates", "rigidly rotating fluid disk with uniform density", "alpha -> 0 gives zero torque"), map[string]string{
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
	q := fmt.Sprintf("A stress tensor has components $\\sigma_{xx} = %s$ MPa, $\\sigma_{yy} = %s$ MPa, $\\sigma_{xy} = %s$ MPa and $\\sigma_{yx} = %s$ MPa. Angular momentum balance requires the symmetric part; compute $(\\sigma_{xy} + \\sigma_{yx})/2$ in MPa.", fmt2(a), fmt2(d), fmt2(b), fmt2(c))
	ex := fmt.Sprintf("Average the two shear components to obtain $(%s + %s)/2 = %s$ MPa.", fmt2(b), fmt2(c), ans)
	return mkProblem(cid, "cons_angular_symmetric_shear", kp, q, ans, ex, meta("MPa", "M L^-1 T^-2", "tension positive", "two-dimensional Cartesian stress components", "nonpolar continuum with vanishing intrinsic couple stress", "sigma_xy = sigma_yx gives the common shear value"), map[string]string{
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
	q := fmt.Sprintf("A solid cylinder of fluid has density %d kg/m³, radius %d cm and height %d cm. It rotates as a rigid body at %s rad/s about its symmetry axis. Compute its angular momentum in kg m²/s.", rho, rCm, hCm, fmt2(omega))
	ex := fmt.Sprintf("For a uniform solid cylinder $I = \\frac{1}{2} m R^2 = \\frac{1}{2}\\rho\\pi R^4 H$, so $L = I\\omega = %s$ kg m²/s.", ans)
	return mkProblem(cid, "cons_angular_cylinder_momentum", kp, q, ans, ex, meta("kg m² s^-1", "M L² T^-1", "positive along rotation axis", "axisymmetric cylindrical coordinates", "rigid-body rotation of uniform incompressible fluid", "omega = 0 gives zero angular momentum"), map[string]string{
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
	q := fmt.Sprintf("A two-dimensional stress state is $\\sigma = [[%d, %d], [%d, %d]]$ in MPa. Compute the largest principal stress in MPa.", a, b, b, c)
	ex := fmt.Sprintf("For a symmetric two-dimensional stress tensor the principal stresses are $(a+c)/2 \\pm \\sqrt{((a-c)/2)^2 + b^2}$, giving a maximum of %s MPa.", ans)
	return mkProblem(cid, "cons_principal_stress_max", kp, q, ans, ex, meta("MPa", "M L^-1 T^-2", "tension positive", "two-dimensional principal stress plane", "symmetric Cauchy stress tensor", "b = 0 gives the larger diagonal stress"), map[string]string{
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
	q := fmt.Sprintf("A plane stress state has $\\sigma_{xx} = %d$ MPa, $\\sigma_{yy} = %d$ MPa and $\\sigma_{xy} = %d$ MPa. Compute the second principal invariant $I_2 = \\det\\sigma = \\sigma_{xx}\\sigma_{yy} - \\sigma_{xy}^2$ in MPa².", a, c, b)
	ex := fmt.Sprintf("The determinant of the two-dimensional stress tensor is $I_2 = (%d)(%d) - (%d)^2 = %s$ MPa².", a, c, b, ans)
	return mkProblem(cid, "cons_principal_stress_invariant", kp, q, ans, ex, meta("MPa²", "M² L^-2 T^-4", "signed invariant", "two-dimensional stress tensor", "symmetric Cauchy stress tensor", "b = 0 gives the product of normal stresses"), map[string]string{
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
	q := fmt.Sprintf("A plane stress state is $\\sigma = [[%d, %d], [%d, %d]]$ in MPa. Compute the maximum in-plane shear stress in MPa.", a, b, b, c)
	ex := fmt.Sprintf("The maximum in-plane shear stress is half the principal stress difference: $\\tau_{max} = \\sqrt{((a-c)/2)^2 + b^2} = %s$ MPa.", ans)
	return mkProblem(cid, "cons_principal_max_shear", kp, q, ans, ex, meta("MPa", "M L^-1 T^-2", "magnitude of shear stress", "plane stress Mohr circle", "symmetric Cauchy stress tensor", "hydrostatic stress a = c, b = 0 gives zero shear"), map[string]string{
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
	q := fmt.Sprintf("A liquid of density %d kg/m³ sits under a surface pressure of %d kPa. Using $g = 9.81$ m/s², compute the absolute hydrostatic pressure in kPa at a depth of %s m.", rho, p0KPa, fmt2(h))
	ex := fmt.Sprintf("Hydrostatic equilibrium gives $p = p_0 + \\rho g h = %d + %d \\times 9.81 \\times %s / 1000 = %s$ kPa.", p0KPa, rho, fmt2(h), ans)
	return mkProblem(cid, "cons_hydrostatic_pressure_depth", kp, q, ans, ex, meta("kPa", "M L^-1 T^-2", "positive absolute pressure", "vertical depth coordinate h", "static incompressible fluid with constant density", "h = 0 gives surface pressure"), map[string]string{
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
	q := fmt.Sprintf("A rectangular block measuring %d cm by %d cm by %d cm is %s percent submerged in a fluid of density %d kg/m³. Using $g = 9.81$ m/s², compute the buoyant force in N.", lCm, wCm, hCm, fmt2(s*100.0), rho)
	ex := fmt.Sprintf("The displaced volume is $lwh \\times s = %s$ m³, so $F_b = \\rho g V_{sub} = %s$ N.", fmt3(vol), ans)
	return mkProblem(cid, "cons_hydrostatic_buoyancy", kp, q, ans, ex, meta("N", "M L T^-2", "positive upward buoyancy", "vertical gravity with submerged block", "Archimedes buoyancy in constant-density static fluid", "fully submerged fraction 1 gives full displaced volume"), map[string]string{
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
	q := fmt.Sprintf("A solid prism of height %d cm and density %d kg/m³ floats upright in a liquid of density %d kg/m³. Compute its submerged depth in cm.", hCm, rhoB, rhoF)
	ex := fmt.Sprintf("Floating equilibrium gives $h_{sub} = h\\,\\rho_b/\\rho_f = %d \\times %d/%d = %s$ cm.", hCm, rhoB, rhoF, ans)
	return mkProblem(cid, "cons_hydrostatic_floating_depth", kp, q, ans, ex, meta("cm", "L", "positive submerged depth", "vertical floating prism", "static floating body with body density below fluid density", "body density approaching fluid density gives full submersion"), map[string]string{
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
	q := fmt.Sprintf("A Newtonian fluid with dynamic viscosity %d mPa s undergoes simple shear at a constant shear rate of %d 1/s. Compute the volumetric viscous dissipation rate in W/m³.", muMPas, gamma)
	ex := fmt.Sprintf("In simple shear the dissipation function is $\\Phi = \\mu \\dot\\gamma^2 = (%d\\times 10^{-3})(%d)^2 = %s$ W/m³.", muMPas, gamma, ans)
	return mkProblem(cid, "cons_energy_shear_dissipation", kp, q, ans, ex, meta("W/m³", "M L^-1 T^-3", "positive dissipation heating the fluid", "simple shear with velocity along x varying in y", "incompressible Newtonian fluid with constant viscosity", "zero shear rate gives zero dissipation"), map[string]string{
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
	question := fmt.Sprintf("A pump moving %d L/s of liquid with density %d kg/m³ against a head of %d m has efficiency %d percent. Using $g = 9.81$ m/s², compute the shaft power input in W.", qLs, rho, hM, etaPct)
	ex := fmt.Sprintf("Useful hydraulic power is $\\rho g Q H$, so the shaft input is $P = \\rho g Q H/\\eta = %s$ W.", ans)
	return mkProblem(cid, "cons_energy_pump_power", kp, question, ans, ex, meta("W", "M L² T^-3", "positive power input to fluid", "vertical pump with inlet and outlet head", "steady incompressible liquid pump with constant efficiency", "eta = 1 gives ideal hydraulic power"), map[string]string{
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
	q := fmt.Sprintf("A pipe of radius %d mm carries a Newtonian liquid of viscosity %d mPa s driven by a pressure gradient of %d Pa/m. Compute the viscous dissipation rate per unit pipe length in mW/m.", rMm, muMPas, gPam)
	ex := fmt.Sprintf("For Hagen-Poiseuille flow $Q = \\pi R^4 G/(8\\mu)$, so dissipation per length is $Q G = \\pi R^4 G^2/(8\\mu) = %s$ mW/m.", ans)
	return mkProblem(cid, "cons_energy_poiseuille_dissipation", kp, q, ans, ex, meta("mW/m", "M L T^-3", "positive dissipation per unit length", "axisymmetric pipe coordinate r", "fully developed laminar Newtonian pipe flow", "G -> 0 gives zero dissipation"), map[string]string{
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
	q := fmt.Sprintf("A Newtonian fluid has dynamic viscosity %d mPa s. At a point the velocity gradients are $\\partial u/\\partial y = %d$ 1/s and $\\partial v/\\partial x = %d$ 1/s. Compute the shear stress $\\tau_{xy} = \\mu(\\partial u/\\partial y + \\partial v/\\partial x)$ in Pa.", muMPas, bInv, cInv)
	ex := fmt.Sprintf("The objective Newtonian law uses the symmetric velocity gradient, giving $\\tau_{xy} = \\mu(%d + %d) = %s$ Pa.", bInv, cInv, ans)
	return mkProblem(cid, "cons_objectivity_newtonian_shear", kp, q, ans, ex, meta("Pa", "M L^-1 T^-2", "signed shear stress component", "two-dimensional Cartesian point", "isotropic Newtonian fluid with constant viscosity", "solid-body rotation b = -c gives zero stress"), map[string]string{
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
	q := fmt.Sprintf("A frame-indifferent constitutive model depends on the rate-of-strain norm $\\sqrt{D:D}$ for symmetric $D = [[%s, %s], [%s, %s]]$ in 1/s. Compute this scalar invariant in 1/s.", fmt2(a), fmt2(b), fmt2(b), fmt2(c))
	ex := fmt.Sprintf("For a symmetric tensor $D:D = a^2 + c^2 + 2b^2$, so the norm is %s 1/s.", ans)
	return mkProblem(cid, "cons_objectivity_strain_norm", kp, q, ans, ex, meta("s^-1", "T^-1", "nonnegative invariant magnitude", "two-dimensional symmetric tensor space", "objective scalar invariant under rigid rotations", "zero tensor gives zero norm"), map[string]string{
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
	q := fmt.Sprintf("An Oldroyd-B fluid has viscosity %d mPa s and relaxation time %s s under steady shear at %d 1/s. Compute the first normal stress difference $N_1 = 2\\mu\\lambda\\dot\\gamma^2$ in Pa.", muMPas, fmt2(lam), gamma)
	ex := fmt.Sprintf("The upper-convected derivative generates normal stress through stretching, giving $N_1 = 2\\mu\\lambda\\dot\\gamma^2 = %s$ Pa.", ans)
	return mkProblem(cid, "cons_objectivity_normal_stress", kp, q, ans, ex, meta("Pa", "M L^-1 T^-2", "positive normal stress difference", "simple shear flow with objective upper-convected derivative", "Oldroyd-B fluid in steady shear", "zero shear rate gives zero normal stress"), map[string]string{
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
	q := fmt.Sprintf("A spherical liquid droplet has radius %s mm and surface tension %d mN/m. Compute the Young-Laplace pressure jump across its interface in Pa.", fmt2(Rmm), gamma)
	ex := fmt.Sprintf("For one curved interface $\\Delta p = 2\\gamma/R = 2(%d\\times 10^{-3})/(%s\\times 10^{-3}) = %s$ Pa.", gamma, fmt2(Rmm), ans)
	return mkProblem(cid, "cons_surface_tension_droplet", kp, q, ans, ex, meta("Pa", "M L^-1 T^-2", "higher pressure inside droplet", "spherical interface with outward normal", "static spherical droplet with constant surface tension", "R -> infinity gives zero pressure jump"), map[string]string{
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
	q := fmt.Sprintf("A glass tube of radius %s mm stands in a liquid of density %d kg/m³ and surface tension %d mN/m. The contact angle is %d degrees. Using $g = 9.81$ m/s², compute the capillary rise in mm.", fmt2(rMm), rho, gamma, thetaDeg)
	ex := fmt.Sprintf("Capillary rise is $h = 2\\gamma\\cos\\theta/(\\rho g r)$, which gives %s mm.", ans)
	return mkProblem(cid, "cons_surface_tension_capillary", kp, q, ans, ex, meta("mm", "L", "positive rise for theta < 90 degrees", "vertical capillary tube", "wetting liquid with constant contact angle and density", "theta = 90 degrees gives zero rise"), map[string]string{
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
	q := fmt.Sprintf("A spherical soap bubble in air has radius %s mm and surface tension %d mN/m. Compute the excess pressure inside the bubble in Pa.", fmt2(Rmm), gamma)
	ex := fmt.Sprintf("A soap film has two surfaces, so $\\Delta p = 4\\gamma/R = 4(%d\\times 10^{-3})/(%s\\times 10^{-3}) = %s$ Pa.", gamma, fmt2(Rmm), ans)
	return mkProblem(cid, "cons_surface_tension_soap_bubble", kp, q, ans, ex, meta("Pa", "M L^-1 T^-2", "higher pressure inside bubble", "spherical soap film with inner and outer surface", "spherical bubble with two equal interfaces", "R -> infinity gives zero excess pressure"), map[string]string{
		"gamma_mNm": strconv.Itoa(gamma),
		"R_mm":      fmt2(Rmm),
	})
}
