package mathematicalphysics

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func lorentzianGaugeConcepts() []mpGen {
	return []mpGen{
		{id: "mathphys.rg.lorentzian_causal", label: "Lorentzian manifolds, light cones and causal structure", gen: genLorentzianCausal},
		{id: "mathphys.rg.timelike_geodesics", label: "Spacetime geodesics, proper time and geodesic deviation", gen: genTimelikeGeodesics},
		{id: "mathphys.rg.einstein_equations", label: "Stress-energy conservation and Einstein field equations", gen: genEinsteinEquations},
		{id: "mathphys.rg.schwarzschild", label: "Schwarzschild spacetime, event horizon and Birkhoff theorem", gen: genSchwarzschild},
		{id: "mathphys.rg.kerr_black_holes", label: "Rotating Kerr metric, ergosphere and frame dragging", gen: genKerrBlackHoles},
		{id: "mathphys.rg.energy_singularities", label: "Raychaudhuri equation, energy conditions and singularities", gen: genEnergySingularities},
		{id: "mathphys.rg.gauge_bundles", label: "Principal bundles, gauge potentials and covariant derivatives", gen: genGaugeBundles},
		{id: "mathphys.rg.yang_mills", label: "Yang-Mills curvature, action and field equations", gen: genYangMills},
		{id: "mathphys.rg.instantons_selfdual", label: "Self-dual Yang-Mills fields and BPST instantons", gen: genInstantonsSelfdual},
		{id: "mathphys.rg.topological_charges", label: "Chern-Simons forms, monopoles and topological invariants", gen: genTopologicalCharges},
	}
}

func genLorentzianCausal(kp int) generator.Problem {
	switch kp {
	case 1:
		dt := limit(0, 15)
		dx := limit(-15, 15)
		dy := limit(-15, 15)
		dz := limit(-15, 15)
		ans := -dt*dt + dx*dx + dy*dy + dz*dz
		return mkProblem("lorentz_causal_interval", kp,
			fmt.Sprintf(`A displacement vector in Minkowski spacetime with signature $(-,+,+,+)$ has components $(\Delta t, \Delta x, \Delta y, \Delta z) = (%d, %d, %d, %d)$. Compute the invariant interval $s^2 = -\Delta t^2 + \Delta x^2 + \Delta y^2 + \Delta z^2$.`, dt, dx, dy, dz),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Evaluating gives $s^2 = -(%d)^2 + (%d)^2 + (%d)^2 + (%d)^2 = %d$. Negative values are timelike, zero is null and positive values are spacelike.`, dt, dx, dy, dz, ans),
			physMeta{
				unit: "dimensionless", dimension: "squared spacetime interval",
				signConvention: "signature (-,+,+,+) with timelike vectors having s^2 < 0",
				coordinates:    "inertial Cartesian coordinates (t,x,y,z)",
				modelValidity:  "flat Minkowski metric and constant displacement vector",
				limitingCase:   "light rays satisfy s^2 = 0 and the causal type depends only on the sign of s^2",
			},
			pfacts("dt", dt, "dx", dx, "dy", dy, "dz", dz))
	case 2:
		dt := limit(2, 30)
		dx := limit(-(dt - 1), dt-1)
		ans := math.Sqrt(float64(dt*dt - dx*dx))
		return mkProblem("lorentz_proper_time", kp,
			fmt.Sprintf(`A timelike straight worldline in Minkowski spacetime has coordinate increments $\Delta t = %d$ and $\Delta x = %d$ with $\Delta y = \Delta z = 0$ and speed of light $c = 1$. Compute the proper time $\tau = \sqrt{\Delta t^2 - \Delta x^2}$. Round to 4 decimal places.`, dt, dx),
			fmtFloat4(ans),
			fmt.Sprintf(`Since the displacement is timelike, $\tau = \sqrt{%d^2 - (%d)^2} = \sqrt{%d} = %s$. This is the maximal proper time between the two events.`, dt, dx, dt*dt-dx*dx, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "proper time",
				signConvention: "signature (-,+,+,+) with timelike interval s^2 < 0 and tau = sqrt(-s^2)",
				coordinates:    "one-dimensional spatial motion along x",
				modelValidity:  "causal straight timelike worldline with |dx| < dt",
				limitingCase:   "proper time approaches zero as |dx| approaches dt and equals dt at rest",
			},
			pfacts("dt", dt, "dx", dx))
	default:
		f := limit(1, 30)
		g := limit(1, 30)
		ans := math.Sqrt(float64(g) / float64(f))
		return mkProblem("lorentz_null_slope", kp,
			fmt.Sprintf(`In a two-dimensional static Lorentzian metric $ds^2 = -%d\,dt^2 + %d\,dx^2$ (with positive lapse and spatial metric), null curves satisfy $ds^2 = 0$. Compute the light-cone slope $|dt/dx| = \sqrt{g/f} = \sqrt{%d/%d}$. Round to 4 decimal places.`, f, g, g, f),
			fmtFloat4(ans),
			fmt.Sprintf(`Setting $ds^2 = 0$ gives $|dt/dx| = \sqrt{g/f} = \sqrt{%d/%d} = %s$. A common conformal rescaling $\Omega^2$ multiplies both coefficients and leaves this slope unchanged.`, g, f, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "slope of null curve",
				signConvention: "positive lapse f > 0 and positive spatial metric coefficient g > 0",
				coordinates:    "static two-dimensional Lorentzian chart (t,x)",
				modelValidity:  "two-dimensional Lorentzian metric with no shift or cross term",
				limitingCase:   "slope equals 1 when f = g and diverges as the spatial metric grows",
			},
			pfacts("f", f, "g", g))
	}
}

func genTimelikeGeodesics(kp int) generator.Problem {
	switch kp {
	case 1:
		dt1 := limit(2, 20)
		dx1 := limit(-(dt1 - 1), dt1-1)
		dt2 := limit(2, 20)
		dx2 := limit(-(dt2 - 1), dt2-1)
		ans := math.Sqrt(float64(dt1*dt1-dx1*dx1)) + math.Sqrt(float64(dt2*dt2-dx2*dx2))
		return mkProblem("geodesic_piecewise_proper_time", kp,
			fmt.Sprintf(`A timelike piecewise inertial worldline consists of two segments with increments $(\Delta t_1,\Delta x_1) = (%d,%d)$ and $(\Delta t_2,\Delta x_2) = (%d,%d)$ in units $c = 1$. Compute the total proper time $\tau = \sqrt{\Delta t_1^2-\Delta x_1^2} + \sqrt{\Delta t_2^2-\Delta x_2^2}$. Round to 4 decimal places.`, dt1, dx1, dt2, dx2),
			fmtFloat4(ans),
			fmt.Sprintf(`The two proper times are $\sqrt{%d}$ and $\sqrt{%d}$, so their sum is $%s$. Straightening the worldline increases proper time by the variational principle.`, dt1*dt1-dx1*dx1, dt2*dt2-dx2*dx2, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "proper time",
				signConvention: "signature (-,+,+,+) with positive proper time along timelike segments",
				coordinates:    "two inertial segments in 1+1 Minkowski spacetime",
				modelValidity:  "piecewise timelike worldline with each segment satisfying |dx| < dt",
				limitingCase:   "proper time is additive over segments and is maximal for the straight inertial path",
			},
			pfacts("dt1", dt1, "dx1", dx1, "dt2", dt2, "dx2", dx2))
	case 2:
		M := limit(1, 10)
		r := 2*M + limit(1, 30)
		uT := limit(1, 10)
		ans := float64(r-2*M) / float64(r) * float64(uT)
		return mkProblem("geodesic_killing_energy", kp,
			fmt.Sprintf(`In Schwarzschild spacetime in geometrized units $G = c = 1$ with mass $M = %d$, a particle at radius $r = %d$ has four-velocity component $u^t = %d$. Using the static Killing vector, compute the conserved specific energy $E = (1-2M/r)u^t$. Round to 4 decimal places.`, M, r, uT),
			fmtFloat4(ans),
			fmt.Sprintf(`The lapse factor is $1 - 2M/r = 1 - %d/%d = %s$. Multiplying by $u^t = %d$ gives $E = %s$.`, 2*M, r, fmtFloat4(float64(r-2*M)/float64(r)), uT, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "specific energy per unit mass",
				signConvention: "static Killing vector K = d/dt with E = -K.u = (1-2M/r)u^t",
				coordinates:    "Schwarzschild exterior coordinates outside the horizon r > 2M",
				modelValidity:  "timelike geodesic in Schwarzschild exterior with conserved Killing energy",
				limitingCase:   "E equals u^t far from the hole and vanishes as the lapse factor approaches zero at the horizon",
			},
			pfacts("M", M, "r", r, "uT", uT))
	default:
		M := limit(1, 15)
		r := 2*M + limit(1, 40)
		xi := limit(1, 10)
		ans := 2.0 * float64(M*xi) / math.Pow(float64(r), 3)
		return mkProblem("geodesic_radial_tidal_acceleration", kp,
			fmt.Sprintf(`In the Schwarzschild field of mass $M = %d$ with geometrized units $G = c = 1$, a radially separated pair has separation $\xi = %d$ at radius $r = %d$. Compute the radial geodesic-deviation acceleration $a_r = 2M\xi/r^3$. Round to 4 decimal places.`, M, xi, r),
			fmtFloat4(ans),
			fmt.Sprintf(`Substituting gives $\Delta a_r = 2 \cdot %d \cdot %d / %d^3 = %s$. The negative transverse tidal acceleration $-M\xi/r^3$ has half the magnitude of the radial stretch.`, M, xi, r, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "inverse length in geometrized units",
				signConvention: "positive radial stretching tidal acceleration for radially separated test masses",
				coordinates:    "Schwarzschild radial geodesic congruence",
				modelValidity:  "weak-field or exterior Schwarzschild geodesic deviation for small separation",
				limitingCase:   "tidal acceleration decays as r^{-3} and diverges as r approaches the curvature singularity",
			},
			pfacts("M", M, "r", r, "xi", xi))
	}
}

func genEinsteinEquations(kp int) generator.Problem {
	switch kp {
	case 1:
		rho := limit(0, 50)
		p := limit(-20, 30)
		ans := -rho + 3*p
		return mkProblem("einstein_stress_trace", kp,
			fmt.Sprintf(`A perfect fluid has energy density $\rho = %d$ and pressure $p = %d$ in units $c = 1$ and metric signature $(-,+,+,+)$. Compute the stress-energy trace $T = T^\mu{}_\mu = -\rho + 3p$.`, rho, p),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Substituting gives $T = -%d + 3 \cdot %d = %d$. Dust has $p = 0$ so its trace is $-\rho$, while radiation has $p = \rho/3$ and vanishing trace.`, rho, p, ans),
			physMeta{
				unit: "dimensionless", dimension: "energy density",
				signConvention: "signature (-,+,+,+) and perfect-fluid T with trace -rho + 3p",
				coordinates:    "local rest frame of a homogeneous perfect fluid",
				modelValidity:  "ideal fluid stress-energy tensor in four spacetime dimensions",
				limitingCase:   "trace equals -rho for dust and zero for radiation",
			},
			pfacts("rho", rho, "p", p))
	case 2:
		rho := limit(1, 30)
		p := limit(-10, 30)
		ans := 4.0 * math.Pi * float64(rho+3*p)
		return mkProblem("einstein_ricci_t00_source", kp,
			fmt.Sprintf(`For a perfect fluid with energy density $\rho = %d$ and pressure $p = %d$ in geometrized units $G = c = 1$, compute the active gravitational source $R_{00} = 4\pi(\rho + 3p)$ in four spacetime dimensions. Round to 4 decimal places.`, rho, p),
			fmtFloat4(ans),
			fmt.Sprintf(`The trace-reversed Einstein equation gives $R_{00} = 4\pi(%d + 3 \cdot %d) = 4\pi(%d) = %s$. Pressure contributes positively to gravitational focusing in general relativity.`, rho, p, rho+3*p, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "curvature component",
				signConvention: "signature (-,+,+,+) with Einstein equation G_{mu nu} = 8pi T_{mu nu}",
				coordinates:    "local rest frame of a perfect fluid",
				modelValidity:  "four-dimensional general relativity with geometrized units",
				limitingCase:   "pressureless dust gives R00 = 4pi rho and positive pressure strengthens focusing",
			},
			pfacts("rho", rho, "p", p))
	default:
		n := limit(3, 10)
		Lambda := limit(-10, 20)
		ans := 2.0 * float64(n*Lambda) / float64(n-2)
		return mkProblem("einstein_vacuum_scalar_curvature", kp,
			fmt.Sprintf(`In $n = %d$ spacetime dimensions with cosmological constant $\Lambda = %d$, use the trace of the Einstein equation $R = (2n\Lambda - 2\kappa T)/(n-2)$ in vacuum $T = 0$ to compute the scalar curvature $R$. Round to 4 decimal places.`, n, Lambda),
			fmtFloat4(ans),
			fmt.Sprintf(`For vacuum $T = 0$, $R = 2n\Lambda/(n-2) = 2 \cdot %d \cdot %d / (%d - 2) = %s$. In four dimensions this reduces to $R = 4\Lambda$ for de Sitter or anti-de Sitter spacetime.`, n, Lambda, n, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "inverse length squared",
				signConvention: "Einstein equation with cosmological term and signature (-,+,+,+)",
				coordinates:    "n-dimensional maximally symmetric vacuum spacetime",
				modelValidity:  "vacuum Einstein equation in n >= 3 spacetime dimensions",
				limitingCase:   "n = 4 gives R = 4 Lambda and R vanishes when Lambda = 0",
			},
			pfacts("n", n, "Lambda", Lambda))
	}
}

func genSchwarzschild(kp int) generator.Problem {
	switch kp {
	case 1:
		M := limit(1, 60)
		r := 2*M + limit(1, M+8)
		ans := 48.0 * math.Pow(float64(M)/float64(r), 6)
		return mkProblem("schwarzschild_kretschmann_dimless", kp,
			fmt.Sprintf(`In Schwarzschild spacetime of mass $M = %d$ at radius $r = %d$ with geometrized units $G = c = 1$, the Kretschmann invariant is $K = 48M^2/r^6$. Compute the dimensionless combination $K M^4 = 48(M/r)^6$. Round to 4 decimal places.`, M, r),
			fmtFloat4(ans),
			fmt.Sprintf(`Using $M/r = %d/%d$, $K M^4 = 48(%d/%d)^6 = %s$. This invariant diverges as r -> 0 and stays finite at the coordinate horizon r = 2M.`, M, r, M, r, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "dimensionless curvature invariant",
				signConvention: "positive Kretschmann scalar K = R_{abcd}R^{abcd}",
				coordinates:    "Schwarzschild exterior radius r > 2M",
				modelValidity:  "vacuum Schwarzschild solution in four spacetime dimensions",
				limitingCase:   "invariant diverges at the curvature singularity r = 0 and is finite at the horizon",
			},
			pfacts("M", M, "r", r))
	case 2:
		M := limit(1, 25)
		r := 3*M + limit(1, 30)
		ans := float64(M*r*r) / float64(r-3*M)
		return mkProblem("schwarzschild_circular_angular_momentum", kp,
			fmt.Sprintf(`A massive particle moves on a circular timelike orbit of radius $r = %d$ around a Schwarzschild black hole of mass $M = %d$ in geometrized units $G = c = 1$. Compute the squared specific angular momentum $L^2 = M r^2/(r-3M)$. Round to 4 decimal places.`, r, M),
			fmtFloat4(ans),
			fmt.Sprintf(`Substituting gives $L^2 = %d \cdot %d^2/(%d - 3 \cdot %d) = %s$. The formula diverges at the photon sphere $r = 3M$ where no massive circular orbit exists.`, M, r, r, M, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "squared specific angular momentum",
				signConvention: "conserved Killing angular momentum per unit rest mass in geometrized units",
				coordinates:    "equatorial circular Schwarzschild orbit with r > 3M",
				modelValidity:  "timelike circular geodesic outside the photon sphere",
				limitingCase:   "L^2 diverges as r -> 3M+ and approaches M r for large r",
			},
			pfacts("M", M, "r", r))
	default:
		M := limit(1, 30)
		r := 2*M + limit(1, 45)
		lapse := math.Sqrt(1.0 - float64(2*M)/float64(r))
		ans := 1.0 / lapse
		return mkProblem("schwarzschild_redshift_factor", kp,
			fmt.Sprintf(`A static emitter sits at radius $r = %d$ outside a Schwarzschild black hole of mass $M = %d$ in geometrized units $G = c = 1$. Compute the gravitational redshift factor $1+z = (1-2M/r)^{-1/2}$ for light received at infinity. Round to 4 decimal places.`, r, M),
			fmtFloat4(ans),
			fmt.Sprintf(`The lapse is $\sqrt{1 - 2(%d)/%d} = %s$, so $1+z = 1/\sqrt{1-2M/r} = %s$. The factor diverges at the horizon and approaches 1 at large radius.`, M, r, fmtFloat4(lapse), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "redshift factor",
				signConvention: "positive redshift 1+z = E_infinity/E_emitter > 1",
				coordinates:    "static Schwarzschild observer at radius r > 2M",
				modelValidity:  "static emitter and receiver related by the Schwarzschild Killing time",
				limitingCase:   "factor tends to 1 at infinity and diverges as r approaches 2M",
			},
			pfacts("M", M, "r", r))
	}
}

func genKerrBlackHoles(kp int) generator.Problem {
	switch kp {
	case 1:
		M := limit(2, 30)
		a := limit(0, M-1)
		rp := float64(M) + math.Sqrt(float64(M*M-a*a))
		ans := rp
		return mkProblem("kerr_outer_horizon", kp,
			fmt.Sprintf(`A sub-extremal Kerr black hole has mass $M = %d$ and spin parameter $a = %d$ in geometrized units $G = c = 1$. Compute the outer horizon radius $r_+ = M + \sqrt{M^2-a^2}$. Round to 4 decimal places.`, M, a),
			fmtFloat4(ans),
			fmt.Sprintf(`Here $M^2 - a^2 = %d - %d = %d$, so $r_+ = %d + \sqrt{%d} = %s$. The inner horizon is $r_- = M - \sqrt{M^2-a^2}$ and $r_+ + r_- = 2M$.`, M*M, a*a, M*M-a*a, M, M*M-a*a, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "length in geometrized units",
				signConvention: "sub-extremal Kerr with 0 <= a < M and positive outer horizon",
				coordinates:    "Boyer-Lindquist radial coordinate at Delta = 0",
				modelValidity:  "sub-extremal Kerr black hole with |a| < M",
				limitingCase:   "a = 0 gives Schwarzschild r_+ = 2M and a -> M gives extremal r_+ = M",
			},
			pfacts("M", M, "a", a))
	case 2:
		M := limit(2, 30)
		a := limit(1, M-1)
		rp := float64(M) + math.Sqrt(float64(M*M-a*a))
		ans := float64(a) / (2.0 * float64(M) * rp)
		return mkProblem("kerr_horizon_angular_velocity", kp,
			fmt.Sprintf(`For a Kerr black hole of mass $M = %d$ and spin parameter $a = %d$ with outer horizon $r_+$, compute the horizon angular velocity $\Omega_H = a/(2M r_+) = a/(2M(M+\sqrt{M^2-a^2}))$. Round to 4 decimal places.`, M, a),
			fmtFloat4(ans),
			fmt.Sprintf(`The outer horizon is $r_+ = %s$, so $\Omega_H = %d/(2 \cdot %d \cdot %s) = %s$. Frame dragging forces all horizon observers to rotate with this angular velocity.`, fmtFloat4(rp), a, M, fmtFloat4(rp), fmtFloat4(ans)),
			physMeta{
				unit: "inverse length", dimension: "angular frequency in geometrized units",
				signConvention: "positive spin a > 0 gives positive horizon angular velocity",
				coordinates:    "Boyer-Lindquist horizon generator chi = d/dt + Omega_H d/dphi",
				modelValidity:  "sub-extremal rotating Kerr black hole with a > 0",
				limitingCase:   "Omega_H vanishes for a = 0 and reaches 1/(2M) at extremality",
			},
			pfacts("M", M, "a", a))
	default:
		M := limit(2, 30)
		a := limit(1, M-1)
		rp := float64(M) + math.Sqrt(float64(M*M-a*a))
		ans := 1.0 - math.Sqrt(rp/(2.0*float64(M)))
		return mkProblem("kerr_extractable_energy_fraction", kp,
			fmt.Sprintf(`For a Kerr black hole of mass $M = %d$ and spin $a = %d$ with $r_+ = M+\sqrt{M^2-a^2}$, the irreducible mass is $M_{\text{irr}} = \sqrt{M r_+/2}$. Compute the maximum extractable rotational energy fraction $1 - M_{\text{irr}}/M = 1 - \sqrt{r_+/(2M)}$. Round to 4 decimal places.`, M, a),
			fmtFloat4(ans),
			fmt.Sprintf(`With $r_+ = %s$, $r_+/(2M) = %s$ and $\sqrt{r_+/(2M)} = %s$. Thus the extractable fraction is $1 - %s = %s$.`, fmtFloat4(rp), fmtFloat4(rp/(2*float64(M))), fmtFloat4(math.Sqrt(rp/(2*float64(M)))), fmtFloat4(math.Sqrt(rp/(2*float64(M)))), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "energy fraction",
				signConvention: "nonnegative extractable fraction bounded above by the extremal limit",
				coordinates:    "Kerr horizon area and irreducible mass",
				modelValidity:  "sub-extremal Kerr black hole and reversible Penrose extraction",
				limitingCase:   "fraction vanishes for Schwarzschild a = 0 and approaches 1 - 1/sqrt(2) as a -> M",
			},
			pfacts("M", M, "a", a))
	}
}

func genEnergySingularities(kp int) generator.Problem {
	switch kp {
	case 1:
		theta := limit(-10, 10)
		sigma2 := limit(0, 20)
		omega2 := limit(0, 20)
		R00 := limit(0, 20)
		ans := -float64(theta*theta)/3.0 - float64(sigma2) + float64(omega2) - float64(R00)
		return mkProblem("raychaudhuri_timelike_derivative", kp,
			fmt.Sprintf(`In a four-dimensional timelike geodesic congruence the initial expansion is $\theta = %d$, squared shear is $\sigma^2 = %d$, squared vorticity is $\omega^2 = %d$ and $R_{\mu\nu}u^\mu u^\nu = %d$. Compute $d\theta/d\tau = -\theta^2/3 - \sigma^2 + \omega^2 - R_{\mu\nu}u^\mu u^\nu$. Round to 4 decimal places.`, theta, sigma2, omega2, R00),
			fmtFloat4(ans),
			fmt.Sprintf(`Substituting gives $-{%d}^2/3 - %d + %d - %d = %s$. Positive vorticity opposes focusing while shear and positive Ricci curvature drive it.`, theta, sigma2, omega2, R00, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "inverse time squared",
				signConvention: "timelike Raychaudhuri equation in four dimensions with focusing for negative derivative",
				coordinates:    "timelike geodesic congruence with kinematical decomposition",
				modelValidity:  "irrotational or vortical timelike congruence in four spacetime dimensions",
				limitingCase:   "shear-free vorticity-free vacuum geodesics give d theta/d tau = -theta^2/3",
			},
			pfacts("theta", theta, "sigma2", sigma2, "omega2", omega2, "R00", R00))
	case 2:
		rho := limit(1, 40)
		p := limit(-30, 40)
		ans := rho + p
		return mkProblem("energy_condition_nec", kp,
			fmt.Sprintf(`A perfect fluid in units $c = 1$ has energy density $\rho = %d$ and pressure $p = %d$. Compute the null energy condition quantity $\rho + p$; a negative value signals NEC violation.`, rho, p),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The NEC requires $T_{\mu\nu}k^\mu k^\nu = \rho + p \ge 0$ for every null vector $k$. Here $%d + (%d) = %d$.`, rho, p, ans),
			physMeta{
				unit: "dimensionless", dimension: "energy density",
				signConvention: "NEC quantity rho + p nonnegative for ordinary matter",
				coordinates:    "local rest frame of a perfect fluid",
				modelValidity:  "perfect fluid stress-energy tensor in four spacetime dimensions",
				limitingCase:   "NEC saturates for null fluids p = -rho and is violated for p < -rho",
			},
			pfacts("rho", rho, "p", p))
	default:
		d := limit(2, 6)
		theta0 := limit(1, 40)
		ans := float64(d-1) / float64(theta0)
		return mkProblem("raychaudhuri_caustic_bound", kp,
			fmt.Sprintf(`For a timelike geodesic congruence in $d = %d$ spacetime dimensions with initial negative expansion magnitude $|\theta_0| = %d$ and nonnegative shear and Ricci focusing, the Raychaudhuri focusing bound is $\tau_* \le (d-1)/|\theta_0|$. Compute this upper bound on caustic formation time. Round to 4 decimal places.`, d, theta0),
			fmtFloat4(ans),
			fmt.Sprintf(`The negative expansion term is $-\theta^2/(d-1)$. Solving $d\theta/d\tau = -\theta^2/(d-1)$ from $\theta_0 = -%d$ gives $\tau_* = (%d-1)/%d = %s$.`, theta0, d, theta0, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "proper time",
				signConvention: "positive upper bound on caustic time for initially converging congruence",
				coordinates:    "timelike geodesic congruence in d-dimensional spacetime",
				modelValidity:  "Raychaudhuri focusing inequality with nonnegative shear and Ricci term",
				limitingCase:   "four dimensions give 3/|theta_0| and stronger initial convergence shortens the bound",
			},
			pfacts("d", d, "theta0", theta0))
	}
}

func genGaugeBundles(kp int) generator.Problem {
	switch kp {
	case 1:
		d := limit(2, 10)
		N := limit(2, 15)
		ans := d * (N*N - 1)
		return mkProblem("gauge_bundle_connection_components", kp,
			fmt.Sprintf(`For an $SU(%d)$ gauge theory on a $d = %d$-dimensional spacetime, the Lie algebra has dimension $N^2-1$ and a connection has $d$ components per generator. Compute the number of independent gauge-potential components $d(N^2-1)$.`, N, d),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The Lie algebra dimension is $%d^2 - 1 = %d$. Multiplying by the $d = %d$ spacetime index components gives $%d \cdot %d = %d$.`, N, N*N-1, d, d, N*N-1, ans),
			physMeta{
				unit: "dimensionless", dimension: "number of connection components",
				signConvention: "matrix-valued SU(N) connection with d(dim G) components",
				coordinates:    "local trivialization of a principal SU(N) bundle over d-dimensional spacetime",
				modelValidity:  "principal SU(N) bundle with finite-dimensional Lie algebra",
				limitingCase:   "U(1) has one component per dimension and SU(2) has three per dimension",
			},
			pfacts("d", d, "N", N))
	case 2:
		Ax := limit(-50, 50)
		dlx := limit(-20, 20)
		ans := Ax + dlx
		return mkProblem("gauge_bundle_u1_shift", kp,
			fmt.Sprintf(`In abelian gauge theory with gauge parameter $\lambda(x)$ and convention $A'_\mu = A_\mu + \partial_\mu\lambda$, let $A_x = %d$ and $\partial_x\lambda = %d$. Compute the transformed component $A'_x$.`, Ax, dlx),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The abelian connection shifts additively: $A'_x = A_x + \partial_x\lambda = %d + (%d) = %d$. For a pure gauge $A_\mu = -\partial_\mu\lambda$ the curvature vanishes identically.`, Ax, dlx, ans),
			physMeta{
				unit: "dimensionless", dimension: "gauge potential component",
				signConvention: "U(1) gauge transformation A' = A + d lambda",
				coordinates:    "local coordinate x on the base manifold",
				modelValidity:  "abelian U(1) connection on a trivialized patch",
				limitingCase:   "constant gauge parameter leaves A unchanged and a pure gauge has zero field strength",
			},
			pfacts("Ax", Ax, "dlx", dlx))
	default:
		a := limit(-12, 12)
		b := limit(-12, 12)
		ans := 2 * a * b
		return mkProblem("gauge_bundle_su2_commutator", kp,
			fmt.Sprintf(`In an $SU(2)$ gauge theory take $A_x = %d\,\sigma_1$ and $A_y = %d\,\sigma_2$ with commutator $[\sigma_1,\sigma_2] = 2i\sigma_3$. Compute the coefficient of $i\sigma_3$ in the curvature commutator term $[A_x,A_y]$.`, a, b),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`By bilinearity $[A_x,A_y] = (%d)(%d)[\sigma_1,\sigma_2] = %d \cdot 2i\sigma_3 = %d i\sigma_3$. Hence the coefficient of $i\sigma_3$ is $%d$.`, a, b, a*b, ans, ans),
			physMeta{
				unit: "dimensionless", dimension: "Lie-algebra commutator coefficient",
				signConvention: "[sigma_i,sigma_j] = 2i epsilon_ijk sigma_k with Hermitian Pauli matrices",
				coordinates:    "local SU(2) gauge-algebra frame on spacetime",
				modelValidity:  "constant Lie-algebra-valued gauge potentials in a local patch",
				limitingCase:   "abelian commuting potentials have zero commutator term and curvature is linear in derivatives",
			},
			pfacts("a", a, "b", b))
	}
}

func genYangMills(kp int) generator.Problem {
	switch kp {
	case 1:
		d := limit(2, 10)
		N := limit(2, 15)
		ans := (d * (d - 1) / 2) * (N*N - 1)
		return mkProblem("yang_mills_component_count", kp,
			fmt.Sprintf(`For $SU(%d)$ Yang-Mills theory in $d = %d$ spacetime dimensions, each antisymmetric field-strength pair carries $N^2-1$ Lie-algebra components. Compute the number of independent field-strength components $\frac{d(d-1)}{2}(N^2-1)$.`, N, d),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`There are $d(d-1)/2 = %d \cdot %d / 2 = %d$ antisymmetric index pairs and $%d^2 - 1 = %d$ gauge generators. Their product is $%d$.`, d, d-1, d*(d-1)/2, N, N*N-1, ans),
			physMeta{
				unit: "dimensionless", dimension: "number of field-strength components",
				signConvention: "antisymmetric F_{mu nu} in the adjoint representation of SU(N)",
				coordinates:    "d-dimensional spacetime with SU(N) gauge group",
				modelValidity:  "finite-dimensional SU(N) Yang-Mills connection on flat d-dimensional spacetime",
				limitingCase:   "in four dimensions there are six pairs per generator and U(1) has one generator",
			},
			pfacts("d", d, "N", N))
	case 2:
		a := limit(-10, 10)
		b := limit(-10, 10)
		c := limit(-10, 10)
		ans := 2 * (a*a + b*b + c*c)
		return mkProblem("yang_mills_action_density", kp,
			fmt.Sprintf(`For an abelian field strength with independent magnetic components $F_{12} = %d$, $F_{13} = %d$ and $F_{23} = %d$ in Euclidean signature, compute the invariant sum $F_{\mu\nu}F^{\mu\nu} = 2(F_{12}^2 + F_{13}^2 + F_{23}^2)$.`, a, b, c),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Squaring and summing the three components gives $2(%d^2 + %d^2 + %d^2) = %d$. The Euclidean Yang-Mills action density is $\frac{1}{4g^2}F_{\mu\nu}F^{\mu\nu}$.`, a, b, c, ans),
			physMeta{
				unit: "dimensionless", dimension: "squared field strength",
				signConvention: "Euclidean positive-definite metric with F_{mu nu}F^{mu nu} positive",
				coordinates:    "Euclidean field-strength components in a local orthonormal frame",
				modelValidity:  "abelian part of Yang-Mills field strength with constant components",
				limitingCase:   "the invariant vanishes for zero field and is positive otherwise",
			},
			pfacts("a", a, "b", b, "c", c))
	default:
		E := limit(1, 15)
		B := limit(1, 15)
		g := limit(1, 12)
		ans := float64(E*E+B*B) / (2.0 * float64(g*g))
		return mkProblem("yang_mills_energy_density", kp,
			fmt.Sprintf(`In Euclidean Yang-Mills theory the energy density is $\mathcal{E} = \frac{1}{2g^2}(E^2 + B^2)$. For electric magnitude $E = %d$, magnetic magnitude $B = %d$ and coupling $g = %d$, compute $\mathcal{E}$. Round to 4 decimal places.`, E, B, g),
			fmtFloat4(ans),
			fmt.Sprintf(`Substituting gives $\mathcal{E} = (%d^2 + %d^2)/(2 \cdot %d^2) = %d/%d = %s$. Positivity is manifest for real Euclidean fields and positive coupling.`, E, B, g, E*E+B*B, 2*g*g, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "energy density",
				signConvention: "positive Euclidean energy density (E^2 + B^2)/(2g^2)",
				coordinates:    "local orthonormal frame in four Euclidean dimensions",
				modelValidity:  "Euclidean Yang-Mills configuration with real fields and positive coupling",
				limitingCase:   "energy density vanishes only for zero field and grows with fields and inverse coupling",
			},
			pfacts("E", E, "B", B, "g", g))
	}
}

func genInstantonsSelfdual(kp int) generator.Problem {
	switch kp {
	case 1:
		k := limit(-5, 5)
		if k == 0 {
			k = 2
		}
		gNum := limit(1, 10)
		gDen := limit(1, 5)
		ans := 8.0 * math.Pi * math.Pi * float64(absInt(k)) * math.Pow(float64(gDen)/float64(gNum), 2)
		return mkProblem("instanton_bogomolny_action", kp,
			fmt.Sprintf(`A Yang-Mills instanton has topological charge $k = %d$ and coupling $g = %d/%d$. Using the Bogomolny bound $S_{\text{YM}} = 8\pi^2|k|/g^2$, compute the minimal Euclidean action. Round to 4 decimal places.`, k, gNum, gDen),
			fmtFloat4(ans),
			fmt.Sprintf(`Since $1/g^2 = (%d/%d)^2$, the minimal action is $8\pi^2 \cdot %d \cdot (%d/%d)^2 = %s$. Self-dual or anti-self-dual fields saturate this bound.`, gDen, gNum, absInt(k), gDen, gNum, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "Euclidean action in units hbar = 1",
				signConvention: "positive action bound using |k| for self-dual and anti-self-dual sectors",
				coordinates:    "four-dimensional Euclidean space with SU(2) gauge field",
				modelValidity:  "finite-action Yang-Mills instanton with integer topological charge",
				limitingCase:   "action vanishes for trivial charge k = 0 and grows with weak coupling 1/g^2",
			},
			pfacts("k", k, "gNum", gNum, "gDen", gDen))
	case 2:
		e1 := limit(-10, 10)
		e2 := limit(-10, 10)
		e3 := limit(-10, 10)
		b1 := limit(-10, 10)
		b2 := limit(-10, 10)
		b3 := limit(-10, 10)
		ans := e1*e1 + e2*e2 + e3*e3 - b1*b1 - b2*b2 - b3*b3
		return mkProblem("instanton_selfdual_defect", kp,
			fmt.Sprintf(`For a Euclidean Yang-Mills field with color-electric components $E = (%d, %d, %d)$ and color-magnetic components $B = (%d, %d, %d)$, compute the self-duality defect $|E|^2 - |B|^2$.`, e1, e2, e3, b1, b2, b3),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`The squared magnitudes are $|E|^2 = %d$ and $|B|^2 = %d$, so $|E|^2 - |B|^2 = %d$. A self-dual or anti-self-dual configuration requires this defect to vanish.`, e1*e1+e2*e2+e3*e3, b1*b1+b2*b2+b3*b3, ans),
			physMeta{
				unit: "dimensionless", dimension: "squared field strength",
				signConvention: "Euclidean self-duality E^a = +/- B^a with epsilon_1234 = +1",
				coordinates:    "four Euclidean spacetime dimensions in a local color frame",
				modelValidity:  "real Euclidean Yang-Mills curvature components",
				limitingCase:   "defect is zero precisely when the magnitude of E equals that of B",
			},
			pfacts("e1", e1, "e2", e2, "e3", e3, "b1", b1, "b2", b2, "b3", b3))
	default:
		N := limit(2, 20)
		k := limit(1, 10)
		ans := 4 * N * k
		return mkProblem("instanton_framed_moduli_dimension", kp,
			fmt.Sprintf(`For charge $k = %d$ $SU(%d)$ instantons on $\mathbb{R}^4$, the framed moduli space has real dimension $4Nk$. Compute this dimension.`, k, N),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Substituting $N = %d$ and $k = %d$ gives $4 \cdot %d \cdot %d = %d$. The unframed SU(2) case removes global gauge orbits and gives $8k - 3$.`, N, k, N, k, ans),
			physMeta{
				unit: "dimensionless", dimension: "moduli-space dimension",
				signConvention: "framed moduli space dimension 4Nk for SU(N) charge k",
				coordinates:    "instanton moduli space on R^4 with framing at infinity",
				modelValidity:  "finite-action SU(N) instantons with topological charge k >= 1",
				limitingCase:   "SU(2) gives 8k before quotienting and 8k - 3 unframed",
			},
			pfacts("N", N, "k", k))
	}
}

func genTopologicalCharges(kp int) generator.Problem {
	switch kp {
	case 1:
		k := limit(1, 20)
		m := limit(-10, 10)
		ans := k * m
		return mkProblem("topological_cs_shift", kp,
			fmt.Sprintf(`A level-$k$ Chern-Simons action on $S^3$ shifts by $\Delta S_{\text{CS}} = 2\pi k m$ under a degree-$m$ large gauge transformation. For $k = %d$ and $m = %d$, compute the shift divided by $2\pi$.`, k, m),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Dividing the shift by $2\pi$ gives $k m = %d \cdot (%d) = %d$. Single-valuedness of the path-integral phase requires integer level k so the shift is an integer multiple of $2\pi$.`, k, m, ans),
			physMeta{
				unit: "dimensionless", dimension: "Chern-Simons phase numerator",
				signConvention: "shift 2pi k m with integer level k and degree m",
				coordinates:    "three-manifold S^3 with principal bundle map of degree m",
				modelValidity:  "non-abelian Chern-Simons theory with properly quantized integer level",
				limitingCase:   "shift vanishes for trivial degree m = 0 and path-integral invariance fixes integer k",
			},
			pfacts("k", k, "m", m))
	case 2:
		m := limit(1, 20)
		n := limit(1, 15)
		ans := 2.0 * math.Pi * float64(n) / float64(m)
		return mkProblem("topological_dirac_charge", kp,
			fmt.Sprintf(`Dirac quantization in natural units requires $e g_m = 2\pi n$ with integer $n$. For an electric charge $e = %d$ and monopole quantum number $n = %d$, compute the magnetic charge $g_m = 2\pi n/e$. Round to 4 decimal places.`, m, n),
			fmtFloat4(ans),
			fmt.Sprintf(`Substituting gives $g_m = 2\pi \cdot %d / %d = %s$. When this condition holds, the Dirac string carries a multiple of $2\pi$ Aharonov-Bohm phase and becomes unobservable.`, n, m, fmtFloat4(ans)),
			physMeta{
				unit: "inverse charge", dimension: "magnetic charge in natural units",
				signConvention: "Dirac condition e g_m = 2pi n with positive integer n",
				coordinates:    "two-sphere surrounding a magnetic monopole",
				modelValidity:  "minimal Dirac quantization with a single Dirac string",
				limitingCase:   "magnetic charge vanishes as n -> 0 and scales inversely with electric charge",
			},
			pfacts("m", m, "n", n))
	default:
		v := limit(1, 30)
		m := limit(1, 10)
		g := limit(1, 20)
		ans := 4.0 * math.Pi * float64(v*m) / float64(g)
		return mkProblem("topological_bps_monopole_mass", kp,
			fmt.Sprintf(`A BPS monopole has Higgs vacuum expectation value $v = %d$, magnetic charge $m = %d$ and gauge coupling $g = %d$. Compute the BPS mass lower bound $M_{\text{BPS}} = 4\pi v|m|/g$. Round to 4 decimal places.`, v, m, g),
			fmtFloat4(ans),
			fmt.Sprintf(`Substituting gives $M_{\text{BPS}} = 4\pi \cdot %d \cdot %d / %d = %s$. The first-order Bogomolny equation $B_i = \pm D_i\Phi$ saturates this bound.`, v, m, g, fmtFloat4(ans)),
			physMeta{
				unit: "energy", dimension: "mass in natural units hbar = c = 1",
				signConvention: "positive mass bound using the magnitude of magnetic charge m",
				coordinates:    "spherically symmetric t Hooft-Polyakov monopole solution",
				modelValidity:  "BPS limit of a spontaneously broken gauge theory with charge quantization",
				limitingCase:   "bound is linear in v and |m| and inversely proportional to the gauge coupling",
			},
			pfacts("v", v, "m", m, "g", g))
	}
}
