package electromagnetism

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func electrostaticsConcepts() []emGen {
	return []emGen{
		{id: "em.estat.coulomb_law", label: "Coulomb's law and superposition of point charges", gen: genCoulombLaw},
		{id: "em.estat.electric_field", label: "Electric field and field lines", gen: genElectricField},
		{id: "em.estat.gauss_law", label: "Gauss's law for electric flux", gen: genGaussLaw},
		{id: "em.estat.electric_potential", label: "Electric potential and conservative electrostatic fields", gen: genElectricPotential},
		{id: "em.estat.poisson_laplace", label: "Poisson and Laplace equations in electrostatics", gen: genPoissonLaplace},
		{id: "em.estat.energy_electrostatic", label: "Electrostatic potential energy and field energy density", gen: genEnergyElectrostatic},
		{id: "em.estat.conductors_shielding", label: "Electrostatic equilibrium in conductors and shielding", gen: genConductorsShielding},
		{id: "em.estat.uniqueness_boundary", label: "Uniqueness theorems for electrostatic potentials", gen: genUniquenessBoundary},
		{id: "em.estat.method_of_images", label: "Method of images in electrostatics", gen: genMethodOfImages},
		{id: "em.estat.multipole_expansion", label: "Multipole expansion and electric dipoles", gen: genMultipoleExpansion},
	}
}

func genCoulombLaw(kp int) generator.Problem {
	switch kp {
	case 1:
		q1 := randRange(2, 45)
		q2 := randRange(2, 45)
		rCm := randRange(10, 65)
		rM := float64(rCm) / 100.0
		ans := constKe * (float64(q1) * 1e-6) * (float64(q2) * 1e-6) / (rM * rM)
		ansStr := fmt2(ans)
		return makeProblem("estat_coulomb_pair", kp,
			fmt.Sprintf(`Two stationary point charges $q_1 = %d\,\mu\text{C}$ and $q_2 = %d\,\mu\text{C}$ sit in vacuum separated by %d cm. Using $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$, compute the magnitude of the electrostatic force between them in newtons. Round to 2 decimal places.`, q1, q2, rCm),
			ansStr,
			fmt.Sprintf(`Convert separation to %s m and apply Coulomb's law $F = k_e |q_1 q_2| / r^2 = (9 \times 10^9)(%d \times 10^{-6})(%d \times 10^{-6}) / (%s)^2 = %s$ N.`, fmt2(rM), q1, q2, fmt2(rM), ansStr),
			physicsMeta{
				unit: "N", dimension: "M L T^-2",
				signConvention: "magnitude of central repulsive force along line joining charges",
				coordinates:    "1D radial separation r > 0 in vacuum",
				modelValidity:  "point charges at rest in vacuum (electrostatic limit v << c)",
				limitingCase:   "F -> 0 as r -> infinity; F scales as 1/r^2",
			},
			map[string]string{"q1_uC": strconv.Itoa(q1), "q2_uC": strconv.Itoa(q2), "r_cm": strconv.Itoa(rCm)},
		)
	case 2:
		q0 := randRange(2, 16)
		q1 := randRange(4, 40)
		q2 := randRange(2, 36)
		d1 := randRange(1, 6)
		d2 := randRange(1, 6)
		for q1*d2*d2 == q2*d1*d1 {
			q1 = randRange(4, 40)
		}
		// q0 at x=0, q1 at x=-d1 pushes +x, q2 at x=+d2 pushes -x. Force in mN = 9 * q0 * (q1/d1^2 - q2/d2^2)
		fx := 9.0 * float64(q0) * (float64(q1)/float64(d1*d1) - float64(q2)/float64(d2*d2))
		ansStr := fmt2(fx)
		return makeProblem("estat_coulomb_collinear", kp,
			fmt.Sprintf(`A test charge $q_0 = %d\,\mu\text{C}$ sits at the origin on the $x$-axis between $q_1 = %d\,\mu\text{C}$ at $x = -%d\text{ m}$ and $q_2 = %d\,\mu\text{C}$ at $x = +%d\text{ m}$. Taking $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$ and $+x$ to the right, find the net force component $F_x$ on $q_0$ in millinewtons (mN). Round to 2 decimal places.`, q0, q1, d1, q2, d2),
			ansStr,
			fmt.Sprintf(`Charge $q_1$ repels $q_0$ toward $+x$ with $F_{1x} = 9 q_0 q_1 / d_1^2$ mN, while $q_2$ repels $q_0$ toward $-x$ with $F_{2x} = -9 q_0 q_2 / d_2^2$ mN. Superposing gives $F_x = 9(%d)(%d/%d - %d/%d) = %s$ mN.`, q0, q1, d1*d1, q2, d2*d2, ansStr),
			physicsMeta{
				unit: "mN", dimension: "M L T^-2",
				signConvention: "+x points right; repulsive force from left charge is positive and from right charge is negative",
				coordinates:    "1D Cartesian x-axis with test charge at origin",
				modelValidity:  "linear superposition of static point charges in vacuum",
				limitingCase:   "F_x = 0 when q_1/d_1^2 = q_2/d_2^2",
			},
			map[string]string{"q0_uC": strconv.Itoa(q0), "q1_uC": strconv.Itoa(q1), "q2_uC": strconv.Itoa(q2), "d1_m": strconv.Itoa(d1), "d2_m": strconv.Itoa(d2)},
		)
	default:
		q0 := randRange(2, 16)
		q1 := randRange(3, 35)
		q2 := randRange(3, 35)
		d1 := randRange(1, 5)
		d2 := randRange(1, 5)
		fx := 9.0 * float64(q0*q1) / float64(d1*d1)
		fy := 9.0 * float64(q0*q2) / float64(d2*d2)
		fnet := math.Hypot(fx, fy)
		ansStr := fmt2(fnet)
		return makeProblem("estat_coulomb_2d", kp,
			fmt.Sprintf(`A test charge $q_0 = %d\,\mu\text{C}$ sits at the origin $(0, 0)$ in vacuum. Source charge $q_1 = %d\,\mu\text{C}$ lies at $(-%d\text{ m}, 0)$ and source charge $q_2 = %d\,\mu\text{C}$ lies at $(0, -%d\text{ m})$. Using $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$, compute the magnitude of the net electrostatic force on $q_0$ in millinewtons (mN). Round to 2 decimal places.`, q0, q1, d1, q2, d2),
			ansStr,
			fmt.Sprintf(`Orthogonal force components are $F_x = 9(%d)(%d)/%d^2 = %s$ mN and $F_y = 9(%d)(%d)/%d^2 = %s$ mN. Combining via Pythagoras gives $F_{\text{net}} = \sqrt{F_x^2 + F_y^2} = %s$ mN.`, q0, q1, d1, fmt2(fx), q0, q2, d2, fmt2(fy), ansStr),
			physicsMeta{
				unit: "mN", dimension: "M L T^-2",
				signConvention: "positive resultant magnitude from orthogonal Cartesian components",
				coordinates:    "2D Cartesian xy-plane with test charge at origin",
				modelValidity:  "vector superposition of static point charges in vacuum",
				limitingCase:   "reduces to single-charge force along +x when q_2 -> 0",
			},
			map[string]string{"q0_uC": strconv.Itoa(q0), "q1_uC": strconv.Itoa(q1), "q2_uC": strconv.Itoa(q2), "d1_m": strconv.Itoa(d1), "d2_m": strconv.Itoa(d2)},
		)
	}
}

func genElectricField(kp int) generator.Problem {
	switch kp {
	case 1:
		qNc := randRange(5, 140)
		rCm := randRange(10, 95)
		rM := float64(rCm) / 100.0
		eVal := constKe * (float64(qNc) * 1e-9) / (rM * rM)
		ansStr := fmt2(eVal)
		return makeProblem("estat_efield_point", kp,
			fmt.Sprintf(`A stationary point charge $q = %d\text{ nC}$ sits in vacuum. Using $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$, compute the electric field magnitude at distance %d cm from the charge in N/C. Round to 2 decimal places.`, qNc, rCm),
			ansStr,
			fmt.Sprintf(`Apply $E = k_e |q| / r^2$ with $r = %s$ m and $q = %d \times 10^{-9}$ C, giving $E = (9 \times 10^9)(%d \times 10^{-9}) / (%s)^2 = %s$ N/C.`, fmt2(rM), qNc, qNc, fmt2(rM), ansStr),
			physicsMeta{
				unit: "N/C", dimension: "M L T^-3 I^-1",
				signConvention: "radial outward field magnitude for positive source charge",
				coordinates:    "spherical radial distance r from source point",
				modelValidity:  "isolated static point charge in vacuum",
				limitingCase:   "E -> 0 as r -> infinity",
			},
			map[string]string{"q_nC": strconv.Itoa(qNc), "r_cm": strconv.Itoa(rCm)},
		)
	case 2:
		qUc := randRange(2, 45)
		mMg := randRange(2, 40)
		eVm := randRange(12, 95)
		acc := float64(qUc*eVm) / float64(mMg)
		ansStr := fmt2(acc)
		return makeProblem("estat_efield_accel", kp,
			fmt.Sprintf(`A small charged bead of mass %d mg and charge $q = %d\,\mu\text{C}$ is released from rest in a uniform horizontal electric field of magnitude %d V/m (neglecting gravity and drag). Find the magnitude of its acceleration in $\text{m/s}^2$. Round to 2 decimal places.`, mMg, qUc, eVm),
			ansStr,
			fmt.Sprintf(`From $F = qE = ma$, the acceleration is $a = qE/m = (%d \times 10^{-6}\text{ C})(%d\text{ V/m}) / (%d \times 10^{-6}\text{ kg}) = %s$ $\text{m/s}^2$.`, qUc, eVm, mMg, ansStr),
			physicsMeta{
				unit: "m/s^2", dimension: "L T^-2",
				signConvention: "positive charge accelerates in the direction of E",
				coordinates:    "1D axis aligned with uniform field E",
				modelValidity:  "non-relativistic particle in uniform electric field without drag",
				limitingCase:   "a -> 0 when E -> 0 or q -> 0",
			},
			map[string]string{"m_mg": strconv.Itoa(mMg), "q_uC": strconv.Itoa(qUc), "E_Vm": strconv.Itoa(eVm)},
		)
	default:
		qUc := randRange(2, 50)
		rCm := randRange(10, 65)
		zCm := randRange(10, 65)
		rM := float64(rCm) / 100.0
		zM := float64(zCm) / 100.0
		eKn := (constKe * (float64(qUc) * 1e-6) * zM / math.Pow(zM*zM+rM*rM, 1.5)) / 1000.0
		ansStr := fmt2(eKn)
		return makeProblem("estat_efield_ring", kp,
			fmt.Sprintf(`A thin circular ring of radius %d cm carries uniform charge $Q = %d\,\mu\text{C}$ in vacuum. Using $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$, compute the axial electric field magnitude at distance $z = %d\text{ cm}$ along the symmetry axis in kN/C. Round to 2 decimal places.`, rCm, qUc, zCm),
			ansStr,
			fmt.Sprintf(`Use the on-axis ring formula $E_z = k_e Q z / (z^2 + R^2)^{3/2}$ with $R = %s$ m and $z = %s$ m, giving $E_z = %s$ kN/C.`, fmt2(rM), fmt2(zM), ansStr),
			physicsMeta{
				unit: "kN/C", dimension: "M L T^-3 I^-1",
				signConvention: "axial field points along +z away from a positive ring",
				coordinates:    "cylindrical symmetry axis z perpendicular to ring plane",
				modelValidity:  "thin uniformly charged circular ring in vacuum",
				limitingCase:   "E_z -> 0 at z = 0; E_z -> k_e Q / z^2 for z >> R",
			},
			map[string]string{"R_cm": strconv.Itoa(rCm), "Q_uC": strconv.Itoa(qUc), "z_cm": strconv.Itoa(zCm)},
		)
	}
}

func genGaussLaw(kp int) generator.Problem {
	switch kp {
	case 1:
		eField := randRange(15, 180)
		area := randRange(2, 40)
		theta := randRange(10, 80)
		flux := float64(eField*area) * math.Cos(deg2rad(float64(theta)))
		ansStr := fmt2(flux)
		return makeProblem("estat_gauss_tilted_flux", kp,
			fmt.Sprintf(`A uniform electric field of magnitude %d N/C passes through a flat surface of area %d $\text{m}^2$ whose outward unit normal makes an angle of %d degrees with the field. Compute the electric flux through the surface in $\text{N}\cdot\text{m}^2/\text{C}$. Round to 2 decimal places.`, eField, area, theta),
			ansStr,
			fmt.Sprintf(`Electric flux is $\Phi_E = E A \cos\theta = (%d)(%d)\cos(%d^\circ) = %s$ $\text{N}\cdot\text{m}^2/\text{C}$.`, eField, area, theta, ansStr),
			physicsMeta{
				unit: "N m^2/C", dimension: "M L^3 T^-3 I^-1",
				signConvention: "positive flux when E has a component along outward normal n-hat",
				coordinates:    "flat planar surface with angle theta between E and surface normal",
				modelValidity:  "uniform electric field across a planar area",
				limitingCase:   "Phi_E = E A at theta = 0; Phi_E = 0 at theta = 90 degrees",
			},
			map[string]string{"E_NC": strconv.Itoa(eField), "A_m2": strconv.Itoa(area), "theta_deg": strconv.Itoa(theta)},
		)
	case 2:
		q1 := randRange(10, 95)
		q2 := randRange(-45, 65)
		if q1+q2 == 0 {
			q2 += 5
		}
		qExt := randRange(5, 60)
		flux := float64(q1+q2) * 1e-9 / constEps0
		ansStr := fmt2(flux)
		return makeProblem("estat_gauss_enclosed_flux", kp,
			fmt.Sprintf(`A closed Gaussian surface in vacuum encloses two point charges $q_1 = %d\text{ nC}$ and $q_2 = %d\text{ nC}$, while a third charge $q_{\text{ext}} = %d\text{ nC}$ lies outside the surface. Using $\varepsilon_0 = 8.854 \times 10^{-12}\text{ C}^2/(\text{N}\cdot\text{m}^2)$, find the net outward electric flux through the closed surface in $\text{N}\cdot\text{m}^2/\text{C}$. Round to 2 decimal places.`, q1, q2, qExt),
			ansStr,
			fmt.Sprintf(`Only enclosed charges contribute to total Gaussian flux: $Q_{\text{enc}} = %d + (%d) = %d$ nC. Dividing by $\varepsilon_0 = 8.854 \times 10^{-12}$ gives $\Phi_E = Q_{\text{enc}} / \varepsilon_0 = %s$ $\text{N}\cdot\text{m}^2/\text{C}$.`, q1, q2, q1+q2, ansStr),
			physicsMeta{
				unit: "N m^2/C", dimension: "M L^3 T^-3 I^-1",
				signConvention: "outward normal is positive; net positive enclosed charge yields outward flux",
				coordinates:    "closed orientable 3D surface enclosing discrete charges",
				modelValidity:  "exact Gauss law in vacuum regardless of surface geometry",
				limitingCase:   "external charges contribute zero net flux; Phi_E = 0 if Q_enc = 0",
			},
			map[string]string{"q1_nC": strconv.Itoa(q1), "q2_nC": strconv.Itoa(q2), "qext_nC": strconv.Itoa(qExt)},
		)
	default:
		rBig := randRange(25, 85)
		rSmall := randRange(5, rBig-5)
		rhoUc := randRange(2, 50)
		eKv := (float64(rhoUc) * 1e-6 * (float64(rSmall) / 100.0) / (3.0 * constEps0)) / 1000.0
		ansStr := fmt2(eKv)
		return makeProblem("estat_gauss_sphere_inside", kp,
			fmt.Sprintf(`A solid insulating sphere of radius %d cm carries uniform volume charge density $\rho = %d\,\mu\text{C/m}^3$. Using $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$, compute the electric field magnitude at interior radius $r = %d\text{ cm}$ in kV/m. Round to 2 decimal places.`, rBig, rhoUc, rSmall),
			ansStr,
			fmt.Sprintf(`Inside a uniformly charged sphere, Gauss's law gives $E(r) = \rho r / (3\varepsilon_0)$. Substituting $\rho = %d \times 10^{-6}$ $\text{C/m}^3$ and $r = %s$ m yields $E = %s$ kV/m.`, rhoUc, fmt2(float64(rSmall)/100.0), ansStr),
			physicsMeta{
				unit: "kV/m", dimension: "M L T^-3 I^-1",
				signConvention: "radially outward electric field for positive charge density",
				coordinates:    "spherical radius r < R measured from sphere center",
				modelValidity:  "uniformly charged non-conducting sphere in vacuum",
				limitingCase:   "E(0) = 0 at the center; matches exterior point-charge field at r = R",
			},
			map[string]string{"R_cm": strconv.Itoa(rBig), "rho_uCm3": strconv.Itoa(rhoUc), "r_cm": strconv.Itoa(rSmall)},
		)
	}
}

func genElectricPotential(kp int) generator.Problem {
	switch kp {
	case 1:
		q1 := randRange(3, 55)
		q2 := randNonZero(-45, 45)
		r1 := randRange(10, 80)
		r2 := randRange(10, 80)
		v := 900.0 * (float64(q1)/float64(r1) + float64(q2)/float64(r2))
		ansStr := fmt2(v)
		return makeProblem("estat_pot_superposition", kp,
			fmt.Sprintf(`With $V(\infty) = 0$ and $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$, point charge $q_1 = %d\text{ nC}$ sits %d cm from point $P$ and point charge $q_2 = %d\text{ nC}$ sits %d cm from point $P$. Compute the net electric potential at $P$ in volts. Round to 2 decimal places.`, q1, r1, q2, r2),
			ansStr,
			fmt.Sprintf(`Scalar potentials add algebraically: $V = k_e(q_1/r_1 + q_2/r_2) = 900(%d/%d + (%d)/%d) = %s$ V.`, q1, r1, q2, r2, ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "V(infinity) = 0; positive charges contribute positive potential",
				coordinates:    "radial distances r_1 and r_2 to observation point P",
				modelValidity:  "static point charges in vacuum",
				limitingCase:   "V -> 0 as distances approach infinity",
			},
			map[string]string{"q1_nC": strconv.Itoa(q1), "r1_cm": strconv.Itoa(r1), "q2_nC": strconv.Itoa(q2), "r2_cm": strconv.Itoa(r2)},
		)
	case 2:
		qUc := randRange(2, 45)
		vA := randRange(-60, 80)
		dv := randNonZero(-90, 120)
		vB := vA + dv
		work := qUc * (vB - vA)
		ansStr := strconv.Itoa(work)
		return makeProblem("estat_pot_work", kp,
			fmt.Sprintf(`An external agent quasi-statically moves a charge $q = %d\,\mu\text{C}$ from point $A$ at potential %d V to point $B$ at potential %d V. Compute the work done by the external agent in microjoules ($\mu\text{J}$). (enter an exact number)`, qUc, vA, vB),
			ansStr,
			fmt.Sprintf(`External work equals $W_{\text{ext}} = q(V_B - V_A) = (%d\,\mu\text{C})(%d - (%d)\text{ V}) = %s$ $\mu\text{J}$.`, qUc, vB, vA, ansStr),
			physicsMeta{
				unit: "uJ", dimension: "M L^2 T^-2",
				signConvention: "W_ext = +q(V_B - V_A); positive when moving positive charge to higher potential",
				coordinates:    "path-independent endpoints A and B in a conservative electrostatic field",
				modelValidity:  "quasi-static transport with zero change in kinetic energy",
				limitingCase:   "W_ext = 0 along any equipotential surface where V_B = V_A",
			},
			map[string]string{"q_uC": strconv.Itoa(qUc), "VA_V": strconv.Itoa(vA), "VB_V": strconv.Itoa(vB)},
		)
	default:
		a := randRange(2, 22)
		b := randNonZero(-18, 18)
		c := randRange(1, 15)
		x0 := randRange(1, 10)
		y0 := randRange(1, 10)
		ex := -(2*a*x0 + b*y0)
		ansStr := strconv.Itoa(ex)
		return makeProblem("estat_pot_gradient", kp,
			fmt.Sprintf(`An electrostatic potential in the $xy$-plane is given in volts by $V(x, y) = %d x^2 + (%d) x y + %d y^2$, with $x$ and $y$ in meters. Compute the electric field component $E_x$ at $(%d\text{ m}, %d\text{ m})$ in V/m. (enter an exact number)`, a, b, c, x0, y0),
			ansStr,
			fmt.Sprintf(`Differentiating via $E_x = -\partial V / \partial x = -(2(%d)x + (%d)y)$ and substituting $x = %d$ m and $y = %d$ m gives $E_x = %s$ V/m.`, a, b, x0, y0, ansStr),
			physicsMeta{
				unit: "V/m", dimension: "M L T^-3 I^-1",
				signConvention: "E = -grad V points toward decreasing electric potential",
				coordinates:    "2D Cartesian xy-plane in meters",
				modelValidity:  "conservative electrostatic field with curl E = 0",
				limitingCase:   "uniform field when quadratic terms vanish",
			},
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "x0": strconv.Itoa(x0), "y0": strconv.Itoa(y0)},
		)
	}
}

func genPoissonLaplace(kp int) generator.Problem {
	switch kp {
	case 1:
		a := randRange(-25, 25)
		b := randRange(-25, 25)
		c := randRange(-25, 25)
		if a+b+c == 0 {
			a += 3
		}
		ratio := -2 * (a + b + c)
		ansStr := strconv.Itoa(ratio)
		return makeProblem("estat_poisson_rho", kp,
			fmt.Sprintf(`In a space-charge region, the electrostatic potential is $V(x, y, z) = (%d) x^2 + (%d) y^2 + (%d) z^2$ (volts, coordinates in meters). Using Poisson's equation $\nabla^2 V = -\rho/\varepsilon_0$, find the constant value of $\rho/\varepsilon_0$ in $\text{V/m}^2$. (enter an exact number)`, a, b, c),
			ansStr,
			fmt.Sprintf(`The Cartesian Laplacian is $\nabla^2 V = 2(%d) + 2(%d) + 2(%d) = %d$ $\text{V/m}^2$, so $\rho/\varepsilon_0 = -\nabla^2 V = %s$ $\text{V/m}^2$.`, a, b, c, 2*(a+b+c), ansStr),
			physicsMeta{
				unit: "V/m^2", dimension: "M L T^-3 I^-1 L^-1",
				signConvention: "rho/eps_0 = -laplacian(V); positive charge corresponds to negative Laplacian",
				coordinates:    "3D Cartesian (x, y, z) in meters",
				modelValidity:  "static Poisson equation in vacuum",
				limitingCase:   "reduces to Laplace equation when a + b + c = 0",
			},
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c)},
		)
	case 2:
		v1 := randRange(-40, 80)
		dv := randRange(15, 180)
		v2 := v1 + dv
		dCm := randRange(10, 65)
		xCm := randRange(2, dCm-2)
		vx := float64(v1) + float64(v2-v1)*float64(xCm)/float64(dCm)
		ansStr := fmt2(vx)
		return makeProblem("estat_laplace_plates", kp,
			fmt.Sprintf(`Two large parallel conducting plates separated by a charge-free gap sit at $x = 0$ (held at %d V) and $x = %d\text{ cm}$ (held at %d V). Solving the one-dimensional Laplace equation, compute the electric potential at $x = %d\text{ cm}$ in volts. Round to 2 decimal places.`, v1, dCm, v2, xCm),
			ansStr,
			fmt.Sprintf(`In 1D charge-free space, $d^2 V/dx^2 = 0$ yields linear interpolation $V(x) = %d + (%d - (%d))(%d/%d) = %s$ V.`, v1, v2, v1, xCm, dCm, ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "potential increases linearly from plate 1 to plate 2",
				coordinates:    "1D Cartesian coordinate x perpendicular to parallel plates",
				modelValidity:  "charge-free gap with negligible edge fringing",
				limitingCase:   "V(0) = V_1 and V(d) = V_2 at the boundaries",
			},
			map[string]string{"V1_V": strconv.Itoa(v1), "V2_V": strconv.Itoa(v2), "d_cm": strconv.Itoa(dCm), "x_cm": strconv.Itoa(xCm)},
		)
	default:
		a := randRange(3, 45)
		b := randNonZero(-40, 40)
		d := randRange(2, 35)
		c := -(a + b)
		ansStr := strconv.Itoa(c)
		return makeProblem("estat_laplace_harmonic", kp,
			fmt.Sprintf(`A quadrupole trap potential in charge-free space has the form $V(x, y, z) = %d x^2 + (%d) y^2 + c z^2 + %d x y$ (volts, coordinates in meters). What value of the coefficient $c$ (in $\text{V/m}^2$) makes $V$ satisfy Laplace's equation $\nabla^2 V = 0$? (enter an exact number)`, a, b, d),
			ansStr,
			fmt.Sprintf(`The mixed $xy$ term has zero second pure partial derivatives, so $\nabla^2 V = 2(%d) + 2(%d) + 2c = 0$, giving $c = -(%d + (%d)) = %s$ $\text{V/m}^2$.`, a, b, a, b, ansStr),
			physicsMeta{
				unit: "V/m^2", dimension: "M T^-3 I^-1",
				signConvention: "harmonic balance requires sum of quadratic pure coefficients to vanish",
				coordinates:    "3D Cartesian (x, y, z)",
				modelValidity:  "source-free region governed by Laplace's equation",
				limitingCase:   "2D saddle trap recovered when c = 0 and b = -a",
			},
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "d": strconv.Itoa(d)},
		)
	}
}

func genEnergyElectrostatic(kp int) generator.Problem {
	switch kp {
	case 1:
		q1 := randRange(2, 28)
		q2 := randRange(2, 28)
		q3 := -randRange(2, 28)
		aCm := randRange(15, 95)
		uMj := 900.0 * float64(q1*q2+q1*q3+q2*q3) / float64(aCm)
		ansStr := fmt2(uMj)
		return makeProblem("estat_energy_assembly", kp,
			fmt.Sprintf(`Three point charges $q_1 = %d\,\mu\text{C}$, $q_2 = %d\,\mu\text{C}$ and $q_3 = %d\,\mu\text{C}$ sit at the vertices of an equilateral triangle of side %d cm in vacuum. Using $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$, compute the total electrostatic assembly energy $U$ in millijoules (mJ). Round to 2 decimal places.`, q1, q2, q3, aCm),
			ansStr,
			fmt.Sprintf(`Sum the three unordered pairs: $q_1 q_2 + q_1 q_3 + q_2 q_3 = %d$ $\mu\text{C}^2$. With $a = %s$ m, $U = k_e(q_1 q_2 + q_1 q_3 + q_2 q_3)/a = %s$ mJ.`, q1*q2+q1*q3+q2*q3, fmt2(float64(aCm)/100.0), ansStr),
			physicsMeta{
				unit: "mJ", dimension: "M L^2 T^-2",
				signConvention: "U = 0 at infinite mutual separation; negative U denotes a bound configuration",
				coordinates:    "equilateral triangle of side a in vacuum",
				modelValidity:  "point-charge interaction energy excluding self-energy",
				limitingCase:   "U -> 0 as side length a -> infinity",
			},
			map[string]string{"q1_uC": strconv.Itoa(q1), "q2_uC": strconv.Itoa(q2), "q3_uC": strconv.Itoa(q3), "a_cm": strconv.Itoa(aCm)},
		)
	case 2:
		exKv := randRange(12, 98)
		eyKv := randRange(12, 98)
		eSq := float64(exKv*exKv+eyKv*eyKv) * 1e6
		uMjM3 := 0.5 * constEps0 * eSq * 1e3
		ansStr := fmt2(uMjM3)
		return makeProblem("estat_energy_density", kp,
			fmt.Sprintf(`At a point in vacuum, the electric field has orthogonal components $E_x = %d\text{ kV/m}$ and $E_y = %d\text{ kV/m}$. Using $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$, compute the electrostatic field energy density $u_E$ in $\text{mJ/m}^3$. Round to 2 decimal places.`, exKv, eyKv),
			ansStr,
			fmt.Sprintf(`Squared field magnitude is $E^2 = (%d^2 + %d^2) \times 10^6$ $\text{V}^2/\text{m}^2$. Substituting into $u_E = \frac{1}{2}\varepsilon_0 E^2$ gives %s $\text{mJ/m}^3$.`, exKv, eyKv, ansStr),
			physicsMeta{
				unit: "mJ/m^3", dimension: "M L^-1 T^-2",
				signConvention: "field energy density is strictly nonnegative",
				coordinates:    "2D Cartesian field components at a point in vacuum",
				modelValidity:  "linear vacuum electrostatics",
				limitingCase:   "u_E -> 0 quadratically as E -> 0",
			},
			map[string]string{"Ex_kVm": strconv.Itoa(exKv), "Ey_kVm": strconv.Itoa(eyKv)},
		)
	default:
		qUc := randRange(2, 65)
		rCm := randRange(10, 95)
		uMj := 450.0 * float64(qUc*qUc) / float64(rCm)
		ansStr := fmt2(uMj)
		return makeProblem("estat_energy_shell", kp,
			fmt.Sprintf(`An isolated spherical conducting shell of radius %d cm carries total charge $Q = %d\,\mu\text{C}$ in vacuum. Using $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$, compute the total electrostatic energy stored in its electric field in millijoules (mJ). Round to 2 decimal places.`, rCm, qUc),
			ansStr,
			fmt.Sprintf(`Integrating $\frac{1}{2}\varepsilon_0 E^2$ from $r = R$ to infinity gives $U = k_e Q^2 / (2R)$. With $R = %s$ m and $Q = %d \times 10^{-6}$ C, $U = %s$ mJ.`, fmt2(float64(rCm)/100.0), qUc, ansStr),
			physicsMeta{
				unit: "mJ", dimension: "M L^2 T^-2",
				signConvention: "positive self-energy stored in exterior radial field",
				coordinates:    "spherical symmetry around shell center",
				modelValidity:  "isolated conducting sphere in vacuum",
				limitingCase:   "U -> infinity as R -> 0 (classical point-charge self-energy divergence)",
			},
			map[string]string{"R_cm": strconv.Itoa(rCm), "Q_uC": strconv.Itoa(qUc)},
		)
	}
}

func genConductorsShielding(kp int) generator.Problem {
	switch kp {
	case 1:
		qNc := randRange(8, 150)
		aCm2 := randRange(10, 95)
		sigma := (float64(qNc) * 1e-9) / (float64(aCm2) * 1e-4)
		eKv := (sigma / constEps0) / 1000.0
		ansStr := fmt2(eKv)
		return makeProblem("estat_cond_surface_field", kp,
			fmt.Sprintf(`A flat metal conductor surface carries uniform charge $Q = %d\text{ nC}$ distributed over area %d $\text{cm}^2$ in electrostatic equilibrium. Using $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$, compute the electric field magnitude just outside the conductor in kV/m. Round to 2 decimal places.`, qNc, aCm2),
			ansStr,
			fmt.Sprintf(`Surface charge density is $\sigma = Q/A = (%d \times 10^{-9}\text{ C})/(%d \times 10^{-4}\text{ m}^2)$. Just outside a conductor, $E = \sigma/\varepsilon_0 = %s$ kV/m.`, qNc, aCm2, ansStr),
			physicsMeta{
				unit: "kV/m", dimension: "M L T^-3 I^-1",
				signConvention: "field points strictly along outward surface normal for positive sigma",
				coordinates:    "local outward normal coordinate at conductor surface",
				modelValidity:  "ideal conductor in electrostatic equilibrium (E = 0 inside)",
				limitingCase:   "twice the field sigma/(2 eps_0) of an isolated insulating sheet",
			},
			map[string]string{"Q_nC": strconv.Itoa(qNc), "A_cm2": strconv.Itoa(aCm2)},
		)
	case 2:
		qShell := randRange(-75, 95)
		qa := randRange(-45, 65)
		qb := randRange(-45, 65)
		if qShell+qa+qb == 0 {
			qShell += 7
		}
		qOuter := qShell + qa + qb
		ansStr := strconv.Itoa(qOuter)
		return makeProblem("estat_cond_cavity", kp,
			fmt.Sprintf(`A hollow conducting shell carrying net charge $Q_{\text{shell}} = %d\,\mu\text{C}$ encloses an interior cavity containing two point charges $q_a = %d\,\mu\text{C}$ and $q_b = %d\,\mu\text{C}$. In electrostatic equilibrium, what is the induced charge on the outer surface of the conducting shell in $\mu\text{C}$? (enter an exact number)`, qShell, qa, qb),
			ansStr,
			fmt.Sprintf(`Zero interior field inside the conducting wall forces $q_{\text{inner}} = -(q_a + q_b) = %d$ $\mu\text{C}$. Charge conservation gives $q_{\text{outer}} = Q_{\text{shell}} - q_{\text{inner}} = %d + (%d) + (%d) = %s$ $\mu\text{C}$.`, -(qa+qb), qShell, qa, qb, ansStr),
			physicsMeta{
				unit: "uC", dimension: "I T",
				signConvention: "signed algebraic charge conserved across inner and outer surfaces",
				coordinates:    "Gaussian surface embedded inside conducting wall",
				modelValidity:  "closed conducting shell in electrostatic equilibrium",
				limitingCase:   "q_outer = Q_shell when cavity is empty (q_a + q_b = 0)",
			},
			map[string]string{"Qshell_uC": strconv.Itoa(qShell), "qa_uC": strconv.Itoa(qa), "qb_uC": strconv.Itoa(qb)},
		)
	default:
		r1 := randRange(3, 32)
		r2 := randRange(3, 32)
		if r2 == r1 {
			r2++
		}
		q1 := randRange(10, 80)
		q2 := randRange(-20, 75)
		if q1+q2 == 0 {
			q1 += 9
		}
		q1Final := float64(q1+q2) * float64(r1) / float64(r1+r2)
		ansStr := fmt2(q1Final)
		return makeProblem("estat_cond_sharing", kp,
			fmt.Sprintf(`Two widely separated conducting spheres of radii $R_1 = %d\text{ cm}$ and $R_2 = %d\text{ cm}$ initially hold charges $Q_1 = %d\,\mu\text{C}$ and $Q_2 = %d\,\mu\text{C}$. They are connected by a thin conducting wire until electrostatic equilibrium is reached. Find the final charge on sphere 1 in $\mu\text{C}$. Round to 2 decimal places.`, r1, r2, q1, q2),
			ansStr,
			fmt.Sprintf(`Equating potentials $k_e q_1'/R_1 = k_e q_2'/R_2$ with total charge $Q_{\text{tot}} = %d$ $\mu\text{C}$ yields $q_1' = Q_{\text{tot}} R_1 / (R_1 + R_2) = (%d)(%d)/(%d + %d) = %s$ $\mu\text{C}$.`, q1+q2, q1+q2, r1, r1, r2, ansStr),
			physicsMeta{
				unit: "uC", dimension: "I T",
				signConvention: "signed final charge sharing the sign of total charge",
				coordinates:    "isolated spherical radii R_1, R_2 with separation >> R_1 + R_2",
				modelValidity:  "negligible mutual capacitance between distant spheres",
				limitingCase:   "equal split Q_tot/2 when R_1 = R_2",
			},
			map[string]string{"R1_cm": strconv.Itoa(r1), "R2_cm": strconv.Itoa(r2), "Q1_uC": strconv.Itoa(q1), "Q2_uC": strconv.Itoa(q2)},
		)
	}
}

func genUniquenessBoundary(kp int) generator.Problem {
	switch kp {
	case 1:
		a := randRange(2, 16)
		b := randNonZero(-15, 15)
		c := randNonZero(-15, 15)
		v0 := randRange(10, 90)
		x0 := randRange(1, 8)
		y0 := randRange(1, 8)
		r := randRange(1, 5)
		vCenter := a*(x0*x0-y0*y0) + b*x0 + c*y0 + v0
		ansStr := strconv.Itoa(vCenter)
		return makeProblem("estat_uniq_mean_value", kp,
			fmt.Sprintf(`In a charge-free region, the harmonic potential is $V(x, y) = %d(x^2 - y^2) + (%d)x + (%d)y + %d$ (volts, coordinates in meters). By the harmonic mean-value theorem, what is the exact average value of $V$ over a sphere of radius %d m centered at $(%d\text{ m}, %d\text{ m}, 0)$ in volts? (enter an exact number)`, a, b, c, v0, r, x0, y0),
			ansStr,
			fmt.Sprintf(`Because $\nabla^2 V = 2(%d) - 2(%d) = 0$, the spherical mean-value theorem guarantees the surface average equals the center value $V(%d, %d) = %s$ V, independent of the radius %d m.`, a, a, x0, y0, ansStr, r),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "signed electrostatic potential",
				coordinates:    "3D Cartesian coordinates centered at (x_0, y_0, 0)",
				modelValidity:  "harmonic potential in charge-free sphere",
				limitingCase:   "independent of sphere radius R as long as sphere stays charge-free",
			},
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "V0": strconv.Itoa(v0), "R_m": strconv.Itoa(r), "x0": strconv.Itoa(x0), "y0": strconv.Itoa(y0)},
		)
	case 2:
		aCm := randRange(10, 32)
		bCm := randRange(aCm+15, 95)
		rCm := randRange(aCm+2, bCm-2)
		vB := randRange(0, 60)
		vA := vB + randRange(30, 200)
		a, b, r := float64(aCm), float64(bCm), float64(rCm)
		vr := (b*float64(vB)-a*float64(vA))/(b-a) + (a*b*float64(vA-vB))/((b-a)*r)
		ansStr := fmt2(vr)
		return makeProblem("estat_uniq_concentric", kp,
			fmt.Sprintf(`Two concentric spherical conducting shells of radii $a = %d\text{ cm}$ (at %d V) and $b = %d\text{ cm}$ (at %d V) enclose a charge-free vacuum gap. By Dirichlet uniqueness, compute the exact potential at radius $r = %d\text{ cm}$ in volts. Round to 2 decimal places.`, aCm, vA, bCm, vB, rCm),
			ansStr,
			fmt.Sprintf(`Matching the unique spherical harmonic form $V(r) = A + B/r$ to $V(%d) = %d$ V and $V(%d) = %d$ V yields $V(%d) = %s$ V.`, aCm, vA, bCm, vB, rCm, ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "Dirichlet boundary voltages fixed on inner and outer shells",
				coordinates:    "spherical radial coordinate r in (a, b)",
				modelValidity:  "charge-free spherical annular cavity (first uniqueness theorem)",
				limitingCase:   "V(r) -> V_a as r -> a; V(r) -> V_b as r -> b",
			},
			map[string]string{"a_cm": strconv.Itoa(aCm), "VA_V": strconv.Itoa(vA), "b_cm": strconv.Itoa(bCm), "VB_V": strconv.Itoa(vB), "r_cm": strconv.Itoa(rCm)},
		)
	default:
		q1 := randRange(10, 90)
		q2 := randRange(-35, 80)
		if q1+q2 == 0 {
			q1 += 8
		}
		area := randRange(2, 35)
		avgDn := -(float64(q1+q2) * 1e-9) / (constEps0 * float64(area))
		ansStr := fmt2(avgDn)
		return makeProblem("estat_uniq_neumann_flux", kp,
			fmt.Sprintf(`A closed boundary of total surface area %d $\text{m}^2$ in vacuum encloses two conductors carrying charges $Q_1 = %d\text{ nC}$ and $Q_2 = %d\text{ nC}$. Using $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$ and Neumann flux consistency $\oint (\partial V/\partial n)\,dA = -Q_{\text{enc}}/\varepsilon_0$, find the surface-averaged outward normal derivative $\langle \partial V/\partial n \rangle$ in V/m. Round to 2 decimal places.`, area, q1, q2),
			ansStr,
			fmt.Sprintf(`Total enclosed charge is $Q_{\text{enc}} = %d$ nC. Dividing $-Q_{\text{enc}}/(\varepsilon_0 A)$ gives $\langle \partial V/\partial n \rangle = %s$ V/m.`, q1+q2, ansStr),
			physicsMeta{
				unit: "V/m", dimension: "M L T^-3 I^-1",
				signConvention: "outward normal derivative dV/dn = -E_n is negative for positive enclosed charge",
				coordinates:    "closed boundary surface with outward unit normal",
				modelValidity:  "Neumann boundary consistency condition (second uniqueness theorem)",
				limitingCase:   "average normal derivative vanishes when Q_enc = 0",
			},
			map[string]string{"A_m2": strconv.Itoa(area), "Q1_nC": strconv.Itoa(q1), "Q2_nC": strconv.Itoa(q2)},
		)
	}
}

func genMethodOfImages(kp int) generator.Problem {
	switch kp {
	case 1:
		qUc := randRange(2, 65)
		dCm := randRange(10, 95)
		fN := 22.5 * float64(qUc*qUc) / float64(dCm*dCm)
		ansStr := fmt2(fN)
		return makeProblem("estat_img_plane_force", kp,
			fmt.Sprintf(`A point charge $q = %d\,\mu\text{C}$ is held %d cm above an infinite grounded conducting plane in vacuum. Using $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$, compute the magnitude of the attractive electrostatic force pulling the charge toward the plane in newtons. Round to 2 decimal places.`, qUc, dCm),
			ansStr,
			fmt.Sprintf(`An image charge $q' = -%d$ $\mu\text{C}$ at depth %d cm below the plane sits at distance $2d = %s$ m from $q$, giving $F = k_e q^2 / (4d^2) = %s$ N.`, qUc, dCm, fmt2(2.0*float64(dCm)/100.0), ansStr),
			physicsMeta{
				unit: "N", dimension: "M L T^-2",
				signConvention: "attractive force magnitude directed toward grounded plane",
				coordinates:    "half-space z > 0 above grounded plane z = 0",
				modelValidity:  "infinite flat ideal grounded conductor in electrostatics",
				limitingCase:   "F -> 0 as d -> infinity; always attractive regardless of sign of q",
			},
			map[string]string{"q_uC": strconv.Itoa(qUc), "d_cm": strconv.Itoa(dCm)},
		)
	case 2:
		qUc := randRange(5, 95)
		dCm := randRange(10, 60)
		rCm := randRange(1, 60)
		dM := float64(dCm) / 100.0
		rM := float64(rCm) / 100.0
		sigmaMag := float64(qUc) * dM / (2.0 * math.Pi * math.Pow(rM*rM+dM*dM, 1.5))
		ansStr := fmt2(sigmaMag)
		return makeProblem("estat_img_surface_sigma", kp,
			fmt.Sprintf(`A point charge $q = %d\,\mu\text{C}$ sits %d cm directly above an infinite grounded conducting plane. Compute the magnitude of the induced surface charge density $|\sigma(r)|$ on the plane at radial distance $r = %d\text{ cm}$ from the foot of the perpendicular in $\mu\text{C/m}^2$. Round to 2 decimal places.`, qUc, dCm, rCm),
			ansStr,
			fmt.Sprintf(`By the method of images, $|\sigma(r)| = q d / (2\pi (r^2 + d^2)^{3/2})$. Substituting $q = %d$ $\mu\text{C}$, $d = %s$ m and $r = %s$ m yields %s $\mu\text{C/m}^2$.`, qUc, fmt2(dM), fmt2(rM), ansStr),
			physicsMeta{
				unit: "uC/m^2", dimension: "I T L^-2",
				signConvention: "magnitude of induced surface charge density (actual sign is opposite to q)",
				coordinates:    "cylindrical radius r on plane z = 0 beneath charge at (0, 0, d)",
				modelValidity:  "grounded infinite conducting plane in vacuum",
				limitingCase:   "peaks at r = 0 as q/(2 pi d^2); decays as 1/r^3 for r >> d",
			},
			map[string]string{"q_uC": strconv.Itoa(qUc), "d_cm": strconv.Itoa(dCm), "r_cm": strconv.Itoa(rCm)},
		)
	default:
		rCm := randRange(10, 50)
		aCm := randRange(rCm+8, 120)
		qUc := randRange(4, 95)
		qPrime := -float64(qUc*rCm) / float64(aCm)
		ansStr := fmt2(qPrime)
		return makeProblem("estat_img_sphere", kp,
			fmt.Sprintf(`A point charge $q = %d\,\mu\text{C}$ sits at distance $a = %d\text{ cm}$ from the center of a grounded conducting sphere of radius $R = %d\text{ cm}$. Compute the signed image charge $q'$ placed inside the sphere in $\mu\text{C}$. Round to 2 decimal places.`, qUc, aCm, rCm),
			ansStr,
			fmt.Sprintf(`To hold $V = 0$ on the spherical surface, the image charge is $q' = -(R/a)q = -(%d/%d)(%d) = %s$ $\mu\text{C}$ at radius $b = R^2/a$.`, rCm, aCm, qUc, ansStr),
			physicsMeta{
				unit: "uC", dimension: "I T",
				signConvention: "image charge carries opposite sign to external charge q",
				coordinates:    "radial line from sphere center toward external charge (a > R)",
				modelValidity:  "grounded conducting sphere in vacuum (valid only for r >= R)",
				limitingCase:   "q' -> -q as R -> infinity with d = a - R fixed (plane limit)",
			},
			map[string]string{"q_uC": strconv.Itoa(qUc), "a_cm": strconv.Itoa(aCm), "R_cm": strconv.Itoa(rCm)},
		)
	}
}

func genMultipoleExpansion(kp int) generator.Problem {
	switch kp {
	case 1:
		qNc := randRange(3, 55)
		dMm := randRange(2, 25)
		rCm := randRange(25, 95)
		theta := randRange(15, 75)
		v := 90.0 * float64(qNc*dMm) * math.Cos(deg2rad(float64(theta))) / float64(rCm*rCm)
		ansStr := fmt2(v)
		return makeProblem("estat_dipole_potential", kp,
			fmt.Sprintf(`An electric dipole consists of charges $\pm %d\text{ nC}$ separated by %d mm. Using $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$ and the far-field dipole approximation, compute the electric potential at distance %d cm and polar angle %d degrees from the dipole axis in volts. Round to 2 decimal places.`, qNc, dMm, rCm, theta),
			ansStr,
			fmt.Sprintf(`Dipole moment is $p = q d = (%d \times 10^{-9}\text{ C})(%d \times 10^{-3}\text{ m})$. Evaluating $V = k_e p \cos\theta / r^2$ at $r = %s$ m and $\theta = %d^\circ$ gives %s V.`, qNc, dMm, fmt2(float64(rCm)/100.0), theta, ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "p points from -q to +q; potential is positive for 0 <= theta < 90 degrees",
				coordinates:    "spherical coordinates (r, theta) measured from dipole vector p",
				modelValidity:  "far-field multipole regime r >> d",
				limitingCase:   "V = 0 on equatorial plane theta = 90 degrees; decays as 1/r^2",
			},
			map[string]string{"q_nC": strconv.Itoa(qNc), "d_mm": strconv.Itoa(dMm), "r_cm": strconv.Itoa(rCm), "theta_deg": strconv.Itoa(theta)},
		)
	case 2:
		pNcm := randRange(5, 130)
		rCm := randRange(25, 95)
		rM := float64(rCm) / 100.0
		eAx := 2.0 * constKe * (float64(pNcm) * 1e-9) / (rM * rM * rM)
		ansStr := fmt2(eAx)
		return makeProblem("estat_dipole_field", kp,
			fmt.Sprintf(`An ideal electric dipole of moment $p = %d\text{ nC}\cdot\text{m}$ sits at the origin in vacuum. Using $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$, compute the electric field magnitude on the dipole axis at distance %d cm in V/m. Round to 2 decimal places.`, pNcm, rCm),
			ansStr,
			fmt.Sprintf(`On the dipole axis ($\theta = 0$), $E_{\text{axial}} = 2 k_e p / r^3 = 2(9 \times 10^9)(%d \times 10^{-9}) / (%s)^3 = %s$ V/m.`, pNcm, fmt2(rM), ansStr),
			physicsMeta{
				unit: "V/m", dimension: "M L T^-3 I^-1",
				signConvention: "axial dipole field points parallel to p",
				coordinates:    "axial distance r along dipole axis (theta = 0)",
				modelValidity:  "ideal point dipole in vacuum (r >> d)",
				limitingCase:   "twice the equatorial field at equal distance; decays as 1/r^3",
			},
			map[string]string{"p_nCm": strconv.Itoa(pNcm), "r_cm": strconv.Itoa(rCm)},
		)
	default:
		pNcm := randRange(5, 95)
		eKvm := randRange(10, 95)
		theta := randRange(15, 75)
		tau := float64(pNcm*eKvm) * math.Sin(deg2rad(float64(theta)))
		ansStr := fmt2(tau)
		return makeProblem("estat_dipole_torque", kp,
			fmt.Sprintf(`An electric dipole with moment $p = %d\text{ nC}\cdot\text{m}$ is placed in a uniform electric field of magnitude %d kV/m at angle %d degrees to the field. Compute the magnitude of the torque acting on the dipole in $\mu\text{N}\cdot\text{m}$. Round to 2 decimal places.`, pNcm, eKvm, theta),
			ansStr,
			fmt.Sprintf(`Applying $\tau = p E \sin\theta = (%d \times 10^{-9}\text{ C}\cdot\text{m})(%d \times 10^3\text{ V/m})\sin(%d^\circ)$ gives %s $\mu\text{N}\cdot\text{m}$.`, pNcm, eKvm, theta, ansStr),
			physicsMeta{
				unit: "uN m", dimension: "M L^2 T^-2",
				signConvention: "restoring torque tau = p x E aligns p toward E",
				coordinates:    "angle theta between dipole moment p and uniform field E",
				modelValidity:  "rigid dipole in uniform external electric field (zero net force)",
				limitingCase:   "tau = 0 at theta = 0 or 180 degrees; maximum at theta = 90 degrees",
			},
			map[string]string{"p_nCm": strconv.Itoa(pNcm), "E_kVm": strconv.Itoa(eKvm), "theta_deg": strconv.Itoa(theta)},
		)
	}
}
