package electromagnetism

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func dielectricsCircuitsConcepts() []emGen {
	return []emGen{
		{id: "em.diel.capacitance", label: "Capacitance and capacitor networks", gen: genCapacitance},
		{id: "em.diel.polarization_bound", label: "Dielectric polarization and bound charges", gen: genPolarizationBound},
		{id: "em.diel.displacement_field", label: "Electric displacement D and linear dielectrics", gen: genDisplacementField},
		{id: "em.diel.boundary_conditions", label: "Electrostatic boundary conditions across dielectrics", gen: genDielectricBoundary},
		{id: "em.diel.current_continuity", label: "Electric current density and charge continuity", gen: genCurrentContinuity},
		{id: "em.diel.ohms_law_resistance", label: "Ohm's law, resistivity and Joule heating", gen: genOhmsLaw},
		{id: "em.diel.kirchhoff_laws", label: "Kirchhoff's junction and loop rules", gen: genKirchhoffLaws},
		{id: "em.diel.rc_transients", label: "RC charging and discharging transients", gen: genRCTransients},
		{id: "em.diel.rlc_oscillations", label: "RLC transient response and damping", gen: genRLCOscillations},
		{id: "em.diel.ac_impedance", label: "Phasors and AC complex impedance", gen: genACImpedance},
	}
}

func genCapacitance(kp int) generator.Problem {
	switch kp {
	case 1:
		areaCm2 := randRange(40, 450)
		dMm := randRange(1, 12)
		kappa := randRange(1, 12)
		// C in pF = kappa * eps0 * (areaCm2 * 1e-4) / (dMm * 1e-3) * 1e12 = kappa * 8.854 * areaCm2 / (10 * dMm)
		cPf := float64(kappa) * constEps0 * (float64(areaCm2) * 1e-4) / (float64(dMm) * 1e-3) * 1e12
		ansStr := fmt2(cPf)
		return makeProblem("diel_cap_parallel_plate", kp,
			fmt.Sprintf(`A parallel-plate capacitor has plate area %d $\text{cm}^2$, plate separation %d mm and is completely filled with a dielectric of constant $\kappa = %d$. Using $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$, compute its capacitance in picofarads (pF). Round to 2 decimal places.`, areaCm2, dMm, kappa),
			ansStr,
			fmt.Sprintf(`Using $C = \kappa \varepsilon_0 A / d$ with $A = %d \times 10^{-4}$ $\text{m}^2$ and $d = %d \times 10^{-3}$ m gives $C = %s$ pF.`, areaCm2, dMm, ansStr),
			physicsMeta{
				unit: "pF", dimension: "M^-1 L^-2 T^4 I^2",
				signConvention: "capacitance is strictly positive",
				coordinates:    "parallel plates separated by d << sqrt(A)",
				modelValidity:  "uniform linear dielectric with negligible edge fringing",
				limitingCase:   "reduces to vacuum capacitance eps_0 A/d when kappa = 1",
			},
			map[string]string{"A_cm2": strconv.Itoa(areaCm2), "d_mm": strconv.Itoa(dMm), "kappa": strconv.Itoa(kappa)},
		)
	case 2:
		c1 := randRange(2, 40)
		c2 := randRange(2, 40)
		c3 := randRange(2, 40)
		ceq := float64(c1*c2)/float64(c1+c2) + float64(c3)
		ansStr := fmt2(ceq)
		return makeProblem("diel_cap_network", kp,
			fmt.Sprintf(`Two capacitors $C_1 = %d\,\mu\text{F}$ and $C_2 = %d\,\mu\text{F}$ are connected in series. This series pair is wired in parallel with $C_3 = %d\,\mu\text{F}$. Compute the equivalent capacitance of the network in $\mu\text{F}$. Round to 2 decimal places.`, c1, c2, c3),
			ansStr,
			fmt.Sprintf(`The series branch has $C_{12} = C_1 C_2 / (C_1 + C_2) = %d / %d = %s$ $\mu\text{F}$. Adding $C_3 = %d$ $\mu\text{F}$ in parallel gives $C_{\text{eq}} = %s$ $\mu\text{F}$.`, c1*c2, c1+c2, fmt2(float64(c1*c2)/float64(c1+c2)), c3, ansStr),
			physicsMeta{
				unit: "uF", dimension: "M^-1 L^-2 T^4 I^2",
				signConvention: "equivalent capacitance is positive",
				coordinates:    "lumped two-terminal capacitor network",
				modelValidity:  "ideal lossless capacitors in electrostatic equilibrium",
				limitingCase:   "series pair is always smaller than min(C_1, C_2)",
			},
			map[string]string{"C1_uF": strconv.Itoa(c1), "C2_uF": strconv.Itoa(c2), "C3_uF": strconv.Itoa(c3)},
		)
	default:
		cUf := randRange(4, 95)
		volt := randRange(10, 120)
		uMj := 0.5 * float64(cUf*volt*volt) * 1e-3
		ansStr := fmt2(uMj)
		return makeProblem("diel_cap_energy", kp,
			fmt.Sprintf(`A %d $\mu\text{F}$ capacitor is charged to a potential difference of %d V. Compute the electrostatic energy stored in the capacitor in millijoules (mJ). Round to 2 decimal places.`, cUf, volt),
			ansStr,
			fmt.Sprintf(`Stored energy is $U = \frac{1}{2} C V^2 = \frac{1}{2}(%d \times 10^{-6}\text{ F})(%d\text{ V})^2 = %s$ mJ.`, cUf, volt, ansStr),
			physicsMeta{
				unit: "mJ", dimension: "M L^2 T^-2",
				signConvention: "stored energy U >= 0",
				coordinates:    "two-plate capacitor at potential difference V",
				modelValidity:  "linear capacitor below dielectric breakdown voltage",
				limitingCase:   "U scales quadratically with V and vanishes at V = 0",
			},
			map[string]string{"C_uF": strconv.Itoa(cUf), "V_V": strconv.Itoa(volt)},
		)
	}
}

func genPolarizationBound(kp int) generator.Problem {
	switch kp {
	case 1:
		pMag := randRange(10, 160)
		theta := randRange(10, 80)
		sigmaB := float64(pMag) * math.Cos(deg2rad(float64(theta)))
		ansStr := fmt2(sigmaB)
		return makeProblem("diel_pol_sigma_b", kp,
			fmt.Sprintf(`A uniformly polarized dielectric block has polarization magnitude $P = %d\,\mu\text{C/m}^2$ directed at angle %d degrees to the outward unit normal of a flat face. Compute the bound surface charge density $\sigma_b$ on that face in $\mu\text{C/m}^2$. Round to 2 decimal places.`, pMag, theta),
			ansStr,
			fmt.Sprintf(`Applying $\sigma_b = \mathbf{P} \cdot \hat{\mathbf{n}} = P \cos\theta = (%d)\cos(%d^\circ)$ gives %s $\mu\text{C/m}^2$.`, pMag, theta, ansStr),
			physicsMeta{
				unit: "uC/m^2", dimension: "I T L^-2",
				signConvention: "sigma_b = P dot n-hat using outward unit normal from dielectric",
				coordinates:    "planar dielectric boundary with outward normal n-hat",
				modelValidity:  "macroscopic continuum polarization",
				limitingCase:   "sigma_b = P when normal; sigma_b = 0 when P is parallel to face",
			},
			map[string]string{"P_uCm2": strconv.Itoa(pMag), "theta_deg": strconv.Itoa(theta)},
		)
	case 2:
		ax := randRange(-35, 35)
		by := randRange(-35, 35)
		cz := randRange(-35, 35)
		if ax+by+cz == 0 {
			ax += 4
		}
		rhoB := -(ax + by + cz)
		ansStr := strconv.Itoa(rhoB)
		return makeProblem("diel_pol_rho_b", kp,
			fmt.Sprintf(`Inside a dielectric block, the polarization vector in $\mu\text{C/m}^2$ is $\mathbf{P}(x, y, z) = (%d) x\,\hat{\mathbf{x}} + (%d) y\,\hat{\mathbf{y}} + (%d) z\,\hat{\mathbf{z}}$ (with coordinates in meters). Compute the bound volume charge density $\rho_b$ in $\mu\text{C/m}^3$. (enter an exact number)`, ax, by, cz),
			ansStr,
			fmt.Sprintf(`The divergence is $\nabla \cdot \mathbf{P} = %d + (%d) + (%d) = %d$ $\mu\text{C/m}^3$, so $\rho_b = -\nabla \cdot \mathbf{P} = %s$ $\mu\text{C/m}^3$.`, ax, by, cz, ax+by+cz, ansStr),
			physicsMeta{
				unit: "uC/m^3", dimension: "I T L^-3",
				signConvention: "rho_b = -div P",
				coordinates:    "3D Cartesian coordinates in meters",
				modelValidity:  "smooth macroscopic polarization field",
				limitingCase:   "rho_b = 0 for any uniform polarization",
			},
			map[string]string{"ax": strconv.Itoa(ax), "by": strconv.Itoa(by), "cz": strconv.Itoa(cz)},
		)
	default:
		pMag := randRange(12, 120)
		areaCm2 := randRange(10, 90)
		thickCm := randRange(2, 25)
		// p_tot in nC*m = (pMag * 1e-6 C/m^2) * (areaCm2 * 1e-4 m^2) * (thickCm * 1e-2 m) * 1e9 = pMag * areaCm2 * thickCm * 1e-3
		pTot := float64(pMag*areaCm2*thickCm) * 1e-3
		ansStr := fmt2(pTot)
		return makeProblem("diel_pol_total_dipole", kp,
			fmt.Sprintf(`A uniformly polarized dielectric slab has face area %d $\text{cm}^2$, thickness %d cm and polarization magnitude $P = %d\,\mu\text{C/m}^2$. Compute the total electric dipole moment of the slab in $\text{nC}\cdot\text{m}$. Round to 2 decimal places.`, areaCm2, thickCm, pMag),
			ansStr,
			fmt.Sprintf(`Volume is $\mathcal{V} = (%d \times 10^{-4}\text{ m}^2)(%d \times 10^{-2}\text{ m})$. Multiplying by $P = %d \times 10^{-6}$ $\text{C/m}^2$ gives $p_{\text{tot}} = P\mathcal{V} = %s$ $\text{nC}\cdot\text{m}$.`, areaCm2, thickCm, pMag, ansStr),
			physicsMeta{
				unit: "nC m", dimension: "I T L",
				signConvention: "dipole moment aligned with uniform polarization P",
				coordinates:    "rectangular slab of cross-section A and thickness t",
				modelValidity:  "uniform polarization throughout neutral dielectric body",
				limitingCase:   "total bound charge Q_b,surf + Q_b,vol = 0 identically",
			},
			map[string]string{"A_cm2": strconv.Itoa(areaCm2), "t_cm": strconv.Itoa(thickCm), "P_uCm2": strconv.Itoa(pMag)},
		)
	}
}

func genDisplacementField(kp int) generator.Problem {
	switch kp {
	case 1:
		eKvm := randRange(10, 150)
		kappa10 := randRange(15, 95) // kappa = 1.5 to 9.5
		kappa := float64(kappa10) / 10.0
		// D in nC/m^2 = kappa * 8.854e-12 * (eKvm * 1e3) * 1e9 = kappa * 8.854 * eKvm
		dNcm2 := kappa * constEps0 * (float64(eKvm) * 1e3) * 1e9
		ansStr := fmt2(dNcm2)
		return makeProblem("diel_disp_linear", kp,
			fmt.Sprintf(`Inside a linear isotropic dielectric of dielectric constant $\kappa = %s$, the macroscopic electric field has magnitude %d kV/m. Using $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$, compute the magnitude of the electric displacement field $D$ in $\text{nC/m}^2$. Round to 2 decimal places.`, fmt1(kappa), eKvm),
			ansStr,
			fmt.Sprintf(`In a linear dielectric, $D = \kappa \varepsilon_0 E = (%s)(8.854 \times 10^{-12})(%d \times 10^3) = %s$ $\text{nC/m}^2$.`, fmt1(kappa), eKvm, ansStr),
			physicsMeta{
				unit: "nC/m^2", dimension: "I T L^-2",
				signConvention: "D is parallel to E in an isotropic linear dielectric",
				coordinates:    "local field point inside homogeneous dielectric",
				modelValidity:  "linear isotropic dielectric below saturation",
				limitingCase:   "D = eps_0 E in vacuum (kappa = 1)",
			},
			map[string]string{"kappa": fmt1(kappa), "E_kVm": strconv.Itoa(eKvm)},
		)
	case 2:
		eKvm := randRange(10, 150)
		chi10 := randRange(10, 95) // chi_e = 1.0 to 9.5
		chi := float64(chi10) / 10.0
		pNcm2 := chi * constEps0 * (float64(eKvm) * 1e3) * 1e9
		ansStr := fmt2(pNcm2)
		return makeProblem("diel_disp_susceptibility", kp,
			fmt.Sprintf(`A linear dielectric has electric susceptibility $\chi_e = %s$ and sits in a uniform macroscopic electric field of magnitude %d kV/m. Using $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$, compute the induced polarization magnitude $P$ in $\text{nC/m}^2$. Round to 2 decimal places.`, fmt1(chi), eKvm),
			ansStr,
			fmt.Sprintf(`Applying $P = \varepsilon_0 \chi_e E = (8.854 \times 10^{-12})(%s)(%d \times 10^3)$ gives $P = %s$ $\text{nC/m}^2$.`, fmt1(chi), eKvm, ansStr),
			physicsMeta{
				unit: "nC/m^2", dimension: "I T L^-2",
				signConvention: "induced polarization P aligns with E for chi_e > 0",
				coordinates:    "uniform field interior of linear dielectric",
				modelValidity:  "linear isotropic dielectric response",
				limitingCase:   "P -> 0 as chi_e -> 0 (vacuum)",
			},
			map[string]string{"chi_e": fmt1(chi), "E_kVm": strconv.Itoa(eKvm)},
		)
	default:
		sigmaF := randRange(20, 250) // nC/m^2
		kappa10 := randRange(15, 95)
		kappa := float64(kappa10) / 10.0
		dMm := randRange(2, 15)
		// E = sigmaF*1e-9 / (kappa*eps0), V = E * dMm*1e-3
		volt := (float64(sigmaF) * 1e-9) / (kappa * constEps0) * (float64(dMm) * 1e-3)
		ansStr := fmt2(volt)
		return makeProblem("diel_disp_capacitor_v", kp,
			fmt.Sprintf(`Parallel conducting plates separated by %d mm hold free surface charge density $\sigma_f = %d\text{ nC/m}^2$ and enclose a uniform dielectric with $\kappa = %s$. Using $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$, find the potential difference across the plates in volts. Round to 2 decimal places.`, dMm, sigmaF, fmt1(kappa)),
			ansStr,
			fmt.Sprintf(`Free-charge Gauss law gives $D = \sigma_f = %d$ $\text{nC/m}^2$, so $E = D/(\kappa\varepsilon_0)$ and $\Delta V = E d = %s$ V.`, sigmaF, ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "positive potential difference from negative to positive plate",
				coordinates:    "1D normal gap of width d between large parallel plates",
				modelValidity:  "planar symmetry with uniform linear dielectric (curl P = 0)",
				limitingCase:   "reduces to sigma_f d / eps_0 in vacuum (kappa = 1)",
			},
			map[string]string{"d_mm": strconv.Itoa(dMm), "sigmaf_nCm2": strconv.Itoa(sigmaF), "kappa": fmt1(kappa)},
		)
	}
}

func genDielectricBoundary(kp int) generator.Problem {
	switch kp {
	case 1:
		k1 := randRange(1, 8)
		k2 := randRange(2, 12)
		if k2 == k1 {
			k2++
		}
		e1n := randRange(12, 180)
		e2n := float64(e1n*k1) / float64(k2)
		ansStr := fmt2(e2n)
		return makeProblem("diel_bc_normal", kp,
			fmt.Sprintf(`An electrostatic field crosses a flat, free-charge-free interface from dielectric 1 ($\kappa_1 = %d$) into dielectric 2 ($\kappa_2 = %d$). If the normal component in medium 1 is $E_{1\perp} = %d\text{ kV/m}$, find the normal component $E_{2\perp}$ in medium 2 in kV/m. Round to 2 decimal places.`, k1, k2, e1n),
			ansStr,
			fmt.Sprintf(`With $\sigma_f = 0$, $D_\perp$ is continuous: $\kappa_2 E_{2\perp} = \kappa_1 E_{1\perp}$, giving $E_{2\perp} = (%d/%d)(%d) = %s$ kV/m.`, k1, k2, e1n, ansStr),
			physicsMeta{
				unit: "kV/m", dimension: "M L T^-3 I^-1",
				signConvention: "normal component measured along unit normal from medium 1 into medium 2",
				coordinates:    "interface normal coordinate across planar dielectric boundary",
				modelValidity:  "charge-free interface between linear isotropic dielectrics",
				limitingCase:   "E_2perp = E_1perp when kappa_1 = kappa_2; E_2perp -> 0 as kappa_2 -> infinity",
			},
			map[string]string{"k1": strconv.Itoa(k1), "k2": strconv.Itoa(k2), "E1n_kVm": strconv.Itoa(e1n)},
		)
	case 2:
		k1 := randRange(1, 7)
		k2 := randRange(2, 11)
		if k2 == k1 {
			k2++
		}
		e1n := randRange(10, 90)
		e1t := randRange(10, 90)
		e2n := float64(e1n*k1) / float64(k2)
		e2t := float64(e1t)
		e2 := math.Hypot(e2n, e2t)
		ansStr := fmt2(e2)
		return makeProblem("diel_bc_total_field", kp,
			fmt.Sprintf(`At a free-charge-free flat interface from medium 1 ($\kappa_1 = %d$) to medium 2 ($\kappa_2 = %d$), the electric field in medium 1 has normal component $E_{1\perp} = %d\text{ kV/m}$ and tangential component $E_{1\parallel} = %d\text{ kV/m}$. Compute the total electric field magnitude $E_2$ in medium 2 in kV/m. Round to 2 decimal places.`, k1, k2, e1n, e1t),
			ansStr,
			fmt.Sprintf(`Boundary conditions give $E_{2\perp} = (\kappa_1/\kappa_2)E_{1\perp} = %s$ kV/m and $E_{2\parallel} = E_{1\parallel} = %d$ kV/m, so $E_2 = \sqrt{E_{2\perp}^2 + E_{2\parallel}^2} = %s$ kV/m.`, fmt2(e2n), e1t, ansStr),
			physicsMeta{
				unit: "kV/m", dimension: "M L T^-3 I^-1",
				signConvention: "positive field magnitude from continuous E_parallel and continuous D_perp",
				coordinates:    "normal and tangential components relative to planar interface",
				modelValidity:  "charge-free boundary between linear isotropic dielectrics",
				limitingCase:   "E_2 = E_1 when kappa_1 = kappa_2",
			},
			map[string]string{"k1": strconv.Itoa(k1), "k2": strconv.Itoa(k2), "E1n_kVm": strconv.Itoa(e1n), "E1t_kVm": strconv.Itoa(e1t)},
		)
	default:
		k1 := randRange(1, 6)
		k2 := randRange(2, 10)
		if k2 == k1 {
			k2++
		}
		th1 := randRange(12, 68)
		th2 := math.Atan(float64(k2)/float64(k1)*math.Tan(deg2rad(float64(th1)))) * 180.0 / math.Pi
		ansStr := fmt2(th2)
		return makeProblem("diel_bc_refraction", kp,
			fmt.Sprintf(`Electrostatic field lines cross a free-charge-free flat interface from medium 1 ($\kappa_1 = %d$) into medium 2 ($\kappa_2 = %d$), meeting the interface normal at angle $\theta_1 = %d\text{ degrees}$ in medium 1. Find the angle $\theta_2$ from the normal in medium 2 in degrees. Round to 2 decimal places.`, k1, k2, th1),
			ansStr,
			fmt.Sprintf(`From $\tan\theta_2 = (\kappa_2/\kappa_1)\tan\theta_1 = (%d/%d)\tan(%d^\circ)$, taking the arctangent gives $\theta_2 = %s$ degrees.`, k2, k1, th1, ansStr),
			physicsMeta{
				unit: "deg", dimension: "1",
				signConvention: "angles measured from interface normal in [0, 90) degrees",
				coordinates:    "planar dielectric interface normal axis",
				modelValidity:  "static field refraction with sigma_f = 0",
				limitingCase:   "theta_2 = theta_1 when kappa_2 = kappa_1",
			},
			map[string]string{"k1": strconv.Itoa(k1), "k2": strconv.Itoa(k2), "theta1_deg": strconv.Itoa(th1)},
		)
	}
}

func genCurrentContinuity(kp int) generator.Problem {
	switch kp {
	case 1:
		jKAm2 := randRange(5, 95)
		areaMm2 := randRange(2, 60)
		theta := randRange(0, 60)
		// I = (jKAm2 * 1e3 A/m^2) * (areaMm2 * 1e-6 m^2) * cos(theta) = jKAm2 * areaMm2 * 1e-3 * cos(theta) A -> in mA it's jKAm2 * areaMm2 * cos(theta)
		iMa := float64(jKAm2*areaMm2) * math.Cos(deg2rad(float64(theta)))
		ansStr := fmt2(iMa)
		return makeProblem("diel_curr_flux", kp,
			fmt.Sprintf(`A uniform current density of magnitude $J = %d\text{ kA/m}^2$ crosses a flat cross section of area %d $\text{mm}^2$ whose normal makes an angle of %d degrees with $\mathbf{J}$. Compute the total electric current through the cross section in milliamperes (mA). Round to 2 decimal places.`, jKAm2, areaMm2, theta),
			ansStr,
			fmt.Sprintf(`Total current is $I = J A \cos\theta = (%d \times 10^3\text{ A/m}^2)(%d \times 10^{-6}\text{ m}^2)\cos(%d^\circ) = %s$ mA.`, jKAm2, areaMm2, theta, ansStr),
			physicsMeta{
				unit: "mA", dimension: "I",
				signConvention: "positive current along area unit normal",
				coordinates:    "flat planar cross section tilted by theta to J",
				modelValidity:  "uniform macroscopic current density",
				limitingCase:   "I = J A at theta = 0; I = 0 at theta = 90 degrees",
			},
			map[string]string{"J_kAm2": strconv.Itoa(jKAm2), "A_mm2": strconv.Itoa(areaMm2), "theta_deg": strconv.Itoa(theta)},
		)
	case 2:
		ax := randRange(2, 20)
		by := randNonZero(-20, 20)
		cz := randNonZero(-20, 20)
		x0 := randRange(1, 9)
		divJ := 2*ax*x0 + by + cz
		if divJ == 0 {
			by += 3
			divJ = 2*ax*x0 + by + cz
		}
		drhoDt := -divJ
		ansStr := strconv.Itoa(drhoDt)
		return makeProblem("diel_curr_continuity", kp,
			fmt.Sprintf(`Inside a plasma region, the current density in $\text{A/m}^2$ is $\mathbf{J}(x, y, z) = %d x^2\,\hat{\mathbf{x}} + (%d) y\,\hat{\mathbf{y}} + (%d) z\,\hat{\mathbf{z}}$ (coordinates in meters). Using the continuity equation, find $\partial\rho/\partial t$ at $x = %d\text{ m}$ in $\text{C/(m}^3\cdot\text{s)}$. (enter an exact number)`, ax, by, cz, x0),
			ansStr,
			fmt.Sprintf(`Computing $\nabla \cdot \mathbf{J} = 2(%d)(%d) + (%d) + (%d) = %d$ $\text{A/m}^3$, charge continuity gives $\partial\rho/\partial t = -\nabla \cdot \mathbf{J} = %s$ $\text{C/(m}^3\cdot\text{s)}$.`, ax, x0, by, cz, divJ, ansStr),
			physicsMeta{
				unit: "C/(m^3 s)", dimension: "I L^-3",
				signConvention: "positive outward divergence decreases local charge density",
				coordinates:    "3D Cartesian coordinates in meters",
				modelValidity:  "exact local conservation of electric charge",
				limitingCase:   "steady state partial rho / partial t = 0 requires div J = 0",
			},
			map[string]string{"ax": strconv.Itoa(ax), "by": strconv.Itoa(by), "cz": strconv.Itoa(cz), "x0": strconv.Itoa(x0)},
		)
	default:
		iIn := randRange(10, 95)
		iOut := randRange(10, 95)
		if iOut == iIn {
			iOut += 7
		}
		dtMs := randRange(2, 50)
		// dQ = (iIn - iOut) * dtMs * 1e-3 C -> in mC it is (iIn - iOut) * dtMs? Wait: i in mA, dt in s or i in A, dt in ms -> A * ms = mC!
		dqMc := (iIn - iOut) * dtMs
		ansStr := strconv.Itoa(dqMc)
		return makeProblem("diel_curr_charge_change", kp,
			fmt.Sprintf(`A closed control volume receives steady total inward current %d A across one face while steady current %d A exits across the remaining boundary for %d ms. Compute the net change in enclosed electric charge $\Delta Q_{\text{enc}}$ in millicoulombs (mC). (enter an exact number)`, iIn, iOut, dtMs),
			ansStr,
			fmt.Sprintf(`From $dQ_{\text{enc}}/dt = I_{\text{in}} - I_{\text{out}} = %d - %d = %d$ A, over %d ms the enclosed charge changes by $\Delta Q_{\text{enc}} = (%d\text{ A})(%d\text{ ms}) = %s$ mC.`, iIn, iOut, iIn-iOut, dtMs, iIn-iOut, dtMs, ansStr),
			physicsMeta{
				unit: "mC", dimension: "I T",
				signConvention: "net inflow increases enclosed charge; net outflow decreases it",
				coordinates:    "closed control volume with outward normal boundary",
				modelValidity:  "integral charge conservation law",
				limitingCase:   "Delta Q = 0 in steady state when I_in = I_out",
			},
			map[string]string{"Iin_A": strconv.Itoa(iIn), "Iout_A": strconv.Itoa(iOut), "dt_ms": strconv.Itoa(dtMs)},
		)
	}
}

func genOhmsLaw(kp int) generator.Problem {
	switch kp {
	case 1:
		rho10 := randRange(12, 95) // rho = (rho10/10) * 1e-6 ohm*m
		rho := float64(rho10) / 10.0
		length := randRange(2, 35)
		areaMm2 := randRange(2, 40) // 1e-6 m^2 -> 1e-6 cancels!
		res := rho * float64(length) / float64(areaMm2)
		ansStr := fmt2(res)
		return makeProblem("diel_ohm_wire_res", kp,
			fmt.Sprintf(`A uniform alloy wire of resistivity $%s \times 10^{-6}\,\Omega\cdot\text{m}$ has length %d m and cross-sectional area %d $\text{mm}^2$. Compute its electrical resistance in ohms ($\Omega$). Round to 2 decimal places.`, fmt1(rho), length, areaMm2),
			ansStr,
			fmt.Sprintf(`Converting area to %d $\times 10^{-6}$ $\text{m}^2$ cancels $10^{-6}$, giving $R = \rho_e L / A = (%s)(%d) / %d = %s$ $\Omega$.`, areaMm2, fmt1(rho), length, areaMm2, ansStr),
			physicsMeta{
				unit: "ohm", dimension: "M L^2 T^-3 I^-2",
				signConvention: "electrical resistance is strictly positive",
				coordinates:    "uniform cylindrical conductor of length L and area A",
				modelValidity:  "isotropic ohmic metal at constant temperature",
				limitingCase:   "R scales linearly with L and inversely with A",
			},
			map[string]string{"rho_uOhmM": fmt1(rho), "L_m": strconv.Itoa(length), "A_mm2": strconv.Itoa(areaMm2)},
		)
	case 2:
		sigmaMs := randRange(2, 65) // MS/m = 1e6 S/m
		eMvm := randRange(10, 150)  // mV/m = 1e-3 V/m
		// J = sigma * E = sigmaMs * 1e6 * eMvm * 1e-3 = sigmaMs * eMvm * 1e3 A/m^2 = sigmaMs * eMvm kA/m^2
		jKam2 := sigmaMs * eMvm
		ansStr := strconv.Itoa(jKam2)
		return makeProblem("diel_ohm_micro", kp,
			fmt.Sprintf(`A metallic conductor of conductivity $\sigma = %d\text{ MS/m}$ carries steady current driven by a uniform internal electric field of %d mV/m. Compute the current density magnitude $J$ in $\text{kA/m}^2$. (enter an exact number)`, sigmaMs, eMvm),
			ansStr,
			fmt.Sprintf(`Microscopic Ohm's law gives $J = \sigma E = (%d \times 10^6\text{ S/m})(%d \times 10^{-3}\text{ V/m}) = %s$ $\text{kA/m}^2$.`, sigmaMs, eMvm, ansStr),
			physicsMeta{
				unit: "kA/m^2", dimension: "I L^-2",
				signConvention: "current density J is parallel to driving electric field E",
				coordinates:    "uniform field interior of ohmic conductor",
				modelValidity:  "linear Drude ohmic conduction at constant temperature",
				limitingCase:   "J -> 0 when E -> 0",
			},
			map[string]string{"sigma_MSm": strconv.Itoa(sigmaMs), "E_mVm": strconv.Itoa(eMvm)},
		)
	default:
		volt := randRange(12, 120)
		res := randRange(3, 60)
		timeS := randRange(5, 45)
		energy := float64(volt*volt) / float64(res) * float64(timeS)
		ansStr := fmt2(energy)
		return makeProblem("diel_ohm_joule", kp,
			fmt.Sprintf(`A %d $\Omega$ heating resistor operates across a steady %d V DC supply for %d s. Compute the total Joule thermal energy dissipated in joules. Round to 2 decimal places.`, res, volt, timeS),
			ansStr,
			fmt.Sprintf(`Power is $P = V^2 / R = %d^2 / %d$ W, so over %d s the dissipated energy is $W = P t = %s$ J.`, volt, res, timeS, ansStr),
			physicsMeta{
				unit: "J", dimension: "M L^2 T^-2",
				signConvention: "dissipated thermal energy is strictly positive",
				coordinates:    "passive two-terminal resistive element",
				modelValidity:  "steady ohmic resistance with negligible temperature drift",
				limitingCase:   "W -> 0 as R -> infinity (open circuit)",
			},
			map[string]string{"R_ohm": strconv.Itoa(res), "V_V": strconv.Itoa(volt), "t_s": strconv.Itoa(timeS)},
		)
	}
}

func genKirchhoffLaws(kp int) generator.Problem {
	switch kp {
	case 1:
		i1 := randRange(5, 65)
		i2 := randRange(5, 65)
		i3 := randRange(2, 55)
		i4 := i1 + i2 - i3
		if i4 == 0 {
			i1 += 4
			i4 = i1 + i2 - i3
		}
		ansStr := strconv.Itoa(i4)
		return makeProblem("diel_kcl_junction", kp,
			fmt.Sprintf(`Four wires meet at a circuit junction. Currents $I_1 = %d\text{ mA}$ and $I_2 = %d\text{ mA}$ flow into the junction, while $I_3 = %d\text{ mA}$ leaves the junction. Taking leaving current as positive for the fourth branch, compute the current $I_4$ leaving the junction in mA. (enter an exact number)`, i1, i2, i3),
			ansStr,
			fmt.Sprintf(`By Kirchhoff's junction rule $\sum I_{\text{in}} = \sum I_{\text{out}}$, we have $%d + %d = %d + I_4$, giving $I_4 = %s$ mA.`, i1, i2, i3, ansStr),
			physicsMeta{
				unit: "mA", dimension: "I",
				signConvention: "positive I_4 leaves the node; negative value indicates flow into the node",
				coordinates:    "lumped circuit node",
				modelValidity:  "steady charge conservation at a node with negligible stray capacitance",
				limitingCase:   "reduces to I_4 = I_1 + I_2 when I_3 = 0",
			},
			map[string]string{"I1_mA": strconv.Itoa(i1), "I2_mA": strconv.Itoa(i2), "I3_mA": strconv.Itoa(i3)},
		)
	case 2:
		emf := randRange(12, 96)
		rInt := randRange(1, 8)
		rLoad := randRange(4, 45)
		vTerm := float64(emf*rLoad) / float64(rLoad+rInt)
		ansStr := fmt2(vTerm)
		return makeProblem("diel_kvl_terminal", kp,
			fmt.Sprintf(`A DC battery with electromotive force $\mathcal{E} = %d\text{ V}$ and internal resistance $r = %d\,\Omega$ drives an external load resistor $R = %d\,\Omega$ in a single closed loop. Compute the battery's terminal voltage $V_{\text{term}}$ in volts. Round to 2 decimal places.`, emf, rInt, rLoad),
			ansStr,
			fmt.Sprintf(`Loop current is $I = \mathcal{E}/(R + r) = %d / (%d + %d)$ A. Terminal voltage is $V_{\text{term}} = \mathcal{E} - I r = \mathcal{E} R / (R + r) = %s$ V.`, emf, rLoad, rInt, ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "terminal voltage equals potential of positive terminal minus negative terminal",
				coordinates:    "single closed DC circuit loop",
				modelValidity:  "lumped steady-state resistive circuit",
				limitingCase:   "V_term -> E as R -> infinity; V_term -> 0 as R -> 0",
			},
			map[string]string{"E_V": strconv.Itoa(emf), "r_ohm": strconv.Itoa(rInt), "R_ohm": strconv.Itoa(rLoad)},
		)
	default:
		// Two-loop circuit: left branch (E1, R1), right branch (E2, R2), shared center R3. Both positive terminals at top node.
		// Node voltage V_top satisfies (V_top - E1)/R1 + (V_top - E2)/R2 + V_top/R3 = 0
		// V_top = (E1/R1 + E2/R2) / (1/R1 + 1/R2 + 1/R3), I3 = V_top / R3.
		e1 := randRange(10, 60)
		e2 := randRange(4, 48)
		r1 := randRange(2, 16)
		r2 := randRange(2, 16)
		r3 := randRange(2, 16)
		vTop := (float64(e1)/float64(r1) + float64(e2)/float64(r2)) / (1.0/float64(r1) + 1.0/float64(r2) + 1.0/float64(r3))
		i3 := vTop / float64(r3)
		ansStr := fmt2(i3)
		return makeProblem("diel_kvl_two_loop", kp,
			fmt.Sprintf(`A two-loop DC circuit shares a central resistor $R_3 = %d\,\Omega$ between a top node and a grounded bottom node. The left branch connects battery $\mathcal{E}_1 = %d\text{ V}$ (positive terminal up) in series with $R_1 = %d\,\Omega$; the right branch connects battery $\mathcal{E}_2 = %d\text{ V}$ (positive terminal up) in series with $R_2 = %d\,\Omega$. Compute the downward current $I_3$ through $R_3$ in amperes. Round to 2 decimal places.`, r3, e1, r1, e2, r2),
			ansStr,
			fmt.Sprintf(`Applying KCL at the top node of voltage $V_{\text{top}}$ gives $(V_{\text{top}} - %d)/%d + (V_{\text{top}} - %d)/%d + V_{\text{top}}/%d = 0$, yielding $V_{\text{top}} = %s$ V and $I_3 = V_{\text{top}}/R_3 = %s$ A.`, e1, r1, e2, r2, r3, fmt2(vTop), ansStr),
			physicsMeta{
				unit: "A", dimension: "I",
				signConvention: "positive I_3 flows downward from top node to grounded bottom node",
				coordinates:    "two-loop planar network with grounded bottom reference node",
				modelValidity:  "lumped linear DC network obeying KCL and KVL",
				limitingCase:   "reduces to single loop when R_2 -> infinity",
			},
			map[string]string{"R3_ohm": strconv.Itoa(r3), "E1_V": strconv.Itoa(e1), "R1_ohm": strconv.Itoa(r1), "E2_V": strconv.Itoa(e2), "R2_ohm": strconv.Itoa(r2)},
		)
	}
}

func genRCTransients(kp int) generator.Problem {
	switch kp {
	case 1:
		rKohm := randRange(2, 65)
		cUf := randRange(5, 95)
		// tau = (rKohm * 1e3) * (cUf * 1e-6) = rKohm * cUf * 1e-3 s = rKohm * cUf ms
		tauMs := rKohm * cUf
		ansStr := strconv.Itoa(tauMs)
		return makeProblem("diel_rc_tau", kp,
			fmt.Sprintf(`A series $RC$ charging circuit combines a %d $\text{k}\Omega$ resistor with a %d $\mu\text{F}$ capacitor. Compute its time constant $\tau$ in milliseconds (ms). (enter an exact number)`, rKohm, cUf),
			ansStr,
			fmt.Sprintf(`The $RC$ time constant is $\tau = R C = (%d \times 10^3\,\Omega)(%d \times 10^{-6}\text{ F}) = %s$ ms.`, rKohm, cUf, ansStr),
			physicsMeta{
				unit: "ms", dimension: "T",
				signConvention: "time constant tau > 0",
				coordinates:    "time domain t >= 0 after switch closure",
				modelValidity:  "lumped ideal series RC circuit with negligible inductance",
				limitingCase:   "tau -> 0 as R -> 0 (instantaneous idealization)",
			},
			map[string]string{"R_kohm": strconv.Itoa(rKohm), "C_uF": strconv.Itoa(cUf)},
		)
	case 2:
		emf := randRange(12, 120)
		tauMs := randRange(10, 120)
		tMs := randRange(5, 180)
		vc := float64(emf) * (1.0 - math.Exp(-float64(tMs)/float64(tauMs)))
		ansStr := fmt2(vc)
		return makeProblem("diel_rc_charging", kp,
			fmt.Sprintf(`An initially uncharged capacitor in a series $RC$ circuit with time constant $\tau = %d\text{ ms}$ is connected at $t = 0$ to a %d V DC source. Compute the capacitor voltage $V_C(t)$ at $t = %d\text{ ms}$ in volts. Round to 2 decimal places.`, tauMs, emf, tMs),
			ansStr,
			fmt.Sprintf(`During charging, $V_C(t) = \mathcal{E}(1 - e^{-t/\tau}) = %d(1 - e^{-%d/%d}) = %s$ V.`, emf, tMs, tauMs, ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "V_C(0) = 0 rising monotonically toward +E",
				coordinates:    "elapsed time t >= 0 since switch closure",
				modelValidity:  "linear time-invariant series RC circuit",
				limitingCase:   "V_C(0) = 0; V_C(t) -> E as t/tau -> infinity",
			},
			map[string]string{"tau_ms": strconv.Itoa(tauMs), "E_V": strconv.Itoa(emf), "t_ms": strconv.Itoa(tMs)},
		)
	default:
		rKohm := randRange(2, 55)
		cUf := randRange(4, 85)
		tHalf := float64(rKohm*cUf) * math.Ln2
		ansStr := fmt2(tHalf)
		return makeProblem("diel_rc_halftime", kp,
			fmt.Sprintf(`A charged %d $\mu\text{F}$ capacitor discharges through a %d $\text{k}\Omega$ resistor. Compute the half-time $t_{1/2}$ required for the capacitor voltage to drop to half its initial value in milliseconds (ms). Round to 2 decimal places.`, cUf, rKohm),
			ansStr,
			fmt.Sprintf(`Setting $e^{-t_{1/2}/\tau} = 1/2$ with $\tau = RC = %d$ ms gives $t_{1/2} = \tau \ln 2 = (%d)\ln 2 = %s$ ms.`, rKohm*cUf, rKohm*cUf, ansStr),
			physicsMeta{
				unit: "ms", dimension: "T",
				signConvention: "positive decay half-time",
				coordinates:    "discharging time domain t >= 0",
				modelValidity:  "source-free exponential RC discharge",
				limitingCase:   "independent of initial voltage V_0 due to linearity",
			},
			map[string]string{"C_uF": strconv.Itoa(cUf), "R_kohm": strconv.Itoa(rKohm)},
		)
	}
}

func genRLCOscillations(kp int) generator.Problem {
	switch kp {
	case 1:
		lMh := randRange(4, 95)
		cUf := randRange(2, 85)
		// omega_0 = 1/sqrt(lMh*1e-3 * cUf*1e-6) = 1/sqrt(lMh*cUf * 1e-9)
		w0 := 1.0 / math.Sqrt(float64(lMh)*1e-3*float64(cUf)*1e-6)
		ansStr := fmt2(w0)
		return makeProblem("diel_rlc_omega0", kp,
			fmt.Sprintf(`An ideal lossless $LC$ circuit has inductance $L = %d\text{ mH}$ and capacitance $C = %d\,\mu\text{F}$. Compute its natural angular oscillation frequency $\omega_0$ in rad/s. Round to 2 decimal places.`, lMh, cUf),
			ansStr,
			fmt.Sprintf(`Applying $\omega_0 = 1/\sqrt{LC}$ with $L = %d \times 10^{-3}$ H and $C = %d \times 10^{-6}$ F gives $\omega_0 = %s$ rad/s.`, lMh, cUf, ansStr),
			physicsMeta{
				unit: "rad/s", dimension: "T^-1",
				signConvention: "positive angular frequency",
				coordinates:    "time-domain series LC oscillator",
				modelValidity:  "ideal zero-resistance LC loop",
				limitingCase:   "omega_0 decreases as either L or C grows",
			},
			map[string]string{"L_mH": strconv.Itoa(lMh), "C_uF": strconv.Itoa(cUf)},
		)
	case 2:
		lMh := randRange(5, 95)
		cUf := randRange(2, 85)
		rc := 2.0 * math.Sqrt((float64(lMh)*1e-3)/(float64(cUf)*1e-6))
		ansStr := fmt2(rc)
		return makeProblem("diel_rlc_rcrit", kp,
			fmt.Sprintf(`A series $RLC$ circuit contains $L = %d\text{ mH}$ and $C = %d\,\mu\text{F}$. Compute the critical resistance $R_c$ that yields critical damping in ohms ($\Omega$). Round to 2 decimal places.`, lMh, cUf),
			ansStr,
			fmt.Sprintf(`Critical damping occurs when $\gamma = \omega_0$, giving $R_c = 2\sqrt{L/C} = 2\sqrt{(%d \times 10^{-3})/(%d \times 10^{-6})} = %s$ $\Omega$.`, lMh, cUf, ansStr),
			physicsMeta{
				unit: "ohm", dimension: "M L^2 T^-3 I^-2",
				signConvention: "positive threshold resistance separating underdamped and overdamped regimes",
				coordinates:    "series RLC transient response",
				modelValidity:  "linear lumped series RLC loop",
				limitingCase:   "R < R_c underdamped; R > R_c overdamped",
			},
			map[string]string{"L_mH": strconv.Itoa(lMh), "C_uF": strconv.Itoa(cUf)},
		)
	default:
		lMh := randRange(10, 80)
		cUf := randRange(2, 40)
		w0 := 1.0 / math.Sqrt(float64(lMh)*1e-3*float64(cUf)*1e-6)
		rCrit := 2.0 * math.Sqrt((float64(lMh)*1e-3)/(float64(cUf)*1e-6))
		// choose R strictly below 0.8 * rCrit so clearly underdamped
		maxR := int(0.8 * rCrit)
		if maxR < 5 {
			maxR = 5
		}
		res := randRange(2, maxR)
		gamma := float64(res) / (2.0 * float64(lMh) * 1e-3)
		wd := math.Sqrt(w0*w0 - gamma*gamma)
		ansStr := fmt2(wd)
		return makeProblem("diel_rlc_omegad", kp,
			fmt.Sprintf(`An underdamped series $RLC$ circuit has $L = %d\text{ mH}$, $C = %d\,\mu\text{F}$ and $R = %d\,\Omega$. Compute its damped angular oscillation frequency $\omega_d$ in rad/s. Round to 2 decimal places.`, lMh, cUf, res),
			ansStr,
			fmt.Sprintf(`With $\omega_0 = 1/\sqrt{LC} = %s$ rad/s and $\gamma = R/(2L) = %s$ $\text{s}^{-1}$, the damped frequency is $\omega_d = \sqrt{\omega_0^2 - \gamma^2} = %s$ rad/s.`, fmt2(w0), fmt2(gamma), ansStr),
			physicsMeta{
				unit: "rad/s", dimension: "T^-1",
				signConvention: "positive damped angular frequency for R < R_c",
				coordinates:    "underdamped series RLC oscillation",
				modelValidity:  "linear lumped series RLC loop with R < 2 sqrt(L/C)",
				limitingCase:   "omega_d -> omega_0 as R -> 0; omega_d -> 0 as R -> R_c",
			},
			map[string]string{"L_mH": strconv.Itoa(lMh), "C_uF": strconv.Itoa(cUf), "R_ohm": strconv.Itoa(res)},
		)
	}
}

func genACImpedance(kp int) generator.Problem {
	switch kp {
	case 1:
		omega := randRange(100, 950)
		lMh := randRange(10, 120)
		cUf := randRange(10, 120)
		xl := float64(omega) * (float64(lMh) * 1e-3)
		xc := 1.0 / (float64(omega) * (float64(cUf) * 1e-6))
		netX := xl - xc
		ansStr := fmt2(netX)
		return makeProblem("diel_ac_reactance", kp,
			fmt.Sprintf(`A series branch with $L = %d\text{ mH}$ and $C = %d\,\mu\text{F}$ is driven by a sinusoidal AC source at angular frequency $\omega = %d\text{ rad/s}$. Compute the signed net reactance $X = X_L - X_C$ in ohms ($\Omega$). Round to 2 decimal places.`, lMh, cUf, omega),
			ansStr,
			fmt.Sprintf(`Inductive reactance is $X_L = \omega L = %s$ $\Omega$ and capacitive reactance is $X_C = 1/(\omega C) = %s$ $\Omega$, so $X = X_L - X_C = %s$ $\Omega$.`, fmt2(xl), fmt2(xc), ansStr),
			physicsMeta{
				unit: "ohm", dimension: "M L^2 T^-3 I^-2",
				signConvention: "positive X is inductive (voltage leads); negative X is capacitive (current leads)",
				coordinates:    "phasor frequency domain with Z = R + j(X_L - X_C)",
				modelValidity:  "sinusoidal steady-state linear AC circuit",
				limitingCase:   "X = 0 at series resonance omega = 1/sqrt(LC)",
			},
			map[string]string{"L_mH": strconv.Itoa(lMh), "C_uF": strconv.Itoa(cUf), "omega_rads": strconv.Itoa(omega)},
		)
	case 2:
		res := randRange(10, 95)
		xl := randRange(10, 120)
		xc := randRange(10, 120)
		vRms := randRange(20, 240)
		zMag := math.Hypot(float64(res), float64(xl-xc))
		iRms := float64(vRms) / zMag
		ansStr := fmt2(iRms)
		return makeProblem("diel_ac_irms", kp,
			fmt.Sprintf(`A series $RLC$ circuit with $R = %d\,\Omega$, $X_L = %d\,\Omega$ and $X_C = %d\,\Omega$ is connected across an AC source with $V_{\text{rms}} = %d\text{ V}$. Compute the steady-state RMS current $I_{\text{rms}}$ in amperes. Round to 2 decimal places.`, res, xl, xc, vRms),
			ansStr,
			fmt.Sprintf(`Impedance magnitude is $|Z| = \sqrt{%d^2 + (%d - %d)^2} = %s$ $\Omega$, so $I_{\text{rms}} = V_{\text{rms}}/|Z| = %d / %s = %s$ A.`, res, xl, xc, fmt2(zMag), vRms, fmt2(zMag), ansStr),
			physicsMeta{
				unit: "A", dimension: "I",
				signConvention: "positive RMS current magnitude",
				coordinates:    "steady-state AC phasor domain",
				modelValidity:  "single-frequency linear series RLC circuit",
				limitingCase:   "I_rms peaks at V_rms/R when X_L = X_C",
			},
			map[string]string{"R_ohm": strconv.Itoa(res), "XL_ohm": strconv.Itoa(xl), "XC_ohm": strconv.Itoa(xc), "Vrms_V": strconv.Itoa(vRms)},
		)
	default:
		res := randRange(10, 90)
		netX := randRange(5, 95)
		vRms := randRange(25, 220)
		zSq := float64(res*res + netX*netX)
		pAvg := float64(vRms*vRms) * float64(res) / zSq
		ansStr := fmt2(pAvg)
		return makeProblem("diel_ac_power", kp,
			fmt.Sprintf(`An AC load of complex impedance $Z = (%d + j\,%d)\,\Omega$ is powered by a %d V (RMS) sinusoidal source. Compute the time-averaged real power $P_{\text{avg}}$ dissipated in watts. Round to 2 decimal places.`, res, netX, vRms),
			ansStr,
			fmt.Sprintf(`With $|Z|^2 = %d^2 + %d^2 = %d$ $\Omega^2$, average power is $P_{\text{avg}} = I_{\text{rms}}^2 R = V_{\text{rms}}^2 R / |Z|^2 = %s$ W.`, res, netX, res*res+netX*netX, ansStr),
			physicsMeta{
				unit: "W", dimension: "M L^2 T^-3",
				signConvention: "real average power dissipated in resistive part R >= 0",
				coordinates:    "phasor impedance Z = R + j X",
				modelValidity:  "sinusoidal steady-state linear AC load",
				limitingCase:   "P_avg = V_rms^2/R when X = 0; P_avg = 0 for purely reactive load R = 0",
			},
			map[string]string{"R_ohm": strconv.Itoa(res), "X_ohm": strconv.Itoa(netX), "Vrms_V": strconv.Itoa(vRms)},
		)
	}
}
