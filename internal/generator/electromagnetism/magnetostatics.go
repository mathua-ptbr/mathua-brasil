package electromagnetism

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func magnetostaticsConcepts() []emGen {
	return []emGen{
		{id: "em.mag.lorentz_force", label: "Magnetic Lorentz force and cyclotron motion", gen: genLorentzForce},
		{id: "em.mag.force_on_currents", label: "Magnetic force and torque on current loops", gen: genForceOnCurrents},
		{id: "em.mag.biot_savart", label: "Biot-Savart law for steady currents", gen: genBiotSavart},
		{id: "em.mag.ampere_law", label: "Ampere's circuital law and magnetostatic curl", gen: genAmpereLaw},
		{id: "em.mag.vector_potential", label: "Magnetic vector potential and Coulomb gauge", gen: genVectorPotential},
		{id: "em.mag.magnetic_dipoles", label: "Magnetic dipole moments and far fields", gen: genMagneticDipoles},
		{id: "em.mag.magnetization_bound", label: "Magnetization and bound currents", gen: genMagnetizationBound},
		{id: "em.mag.auxiliary_field_h", label: "Auxiliary magnetic field H and linear media", gen: genAuxiliaryFieldH},
		{id: "em.mag.magnetic_boundary", label: "Magnetostatic boundary conditions across media", gen: genMagneticBoundary},
		{id: "em.mag.ferromagnetism", label: "Paramagnetism, diamagnetism and ferromagnetism", gen: genFerromagnetism},
	}
}

func genLorentzForce(kp int) generator.Problem {
	switch kp {
	case 1:
		qUc := randRange(2, 45)
		vKms := randRange(5, 85)  // km/s = 1e3 m/s
		bMt := randRange(20, 450) // mT = 1e-3 T
		theta := randRange(15, 85)
		// F in mN = (qUc*1e-6)*(vKms*1e3)*(bMt*1e-3)*sin(theta)*1e3 = qUc * vKms * bMt * 1e-3 * sin(theta)
		fMn := float64(qUc*vKms*bMt) * 1e-3 * math.Sin(deg2rad(float64(theta)))
		ansStr := fmt2(fMn)
		return makeProblem("mag_lorentz_force", kp,
			fmt.Sprintf(`A particle of charge $q = %d\,\mu\text{C}$ moves at %d km/s through a uniform magnetic field of magnitude %d mT at an angle of %d degrees to the field. Compute the magnitude of the magnetic Lorentz force on the particle in millinewtons (mN). Round to 2 decimal places.`, qUc, vKms, bMt, theta),
			ansStr,
			fmt.Sprintf(`Using $F_B = |q| v B \sin\theta = (%d \times 10^{-6}\text{ C})(%d \times 10^3\text{ m/s})(%d \times 10^{-3}\text{ T})\sin(%d^\circ)$ gives $F_B = %s$ mN.`, qUc, vKms, bMt, theta, ansStr),
			physicsMeta{
				unit: "mN", dimension: "M L T^-2",
				signConvention: "magnitude of q(v x B) using right-hand rule",
				coordinates:    "angle theta between velocity v and uniform field B",
				modelValidity:  "point charge moving in a uniform magnetic field (zero work done)",
				limitingCase:   "F_B = 0 for parallel motion theta = 0; maximum at theta = 90 degrees",
			},
			map[string]string{"q_uC": strconv.Itoa(qUc), "v_kms": strconv.Itoa(vKms), "B_mT": strconv.Itoa(bMt), "theta_deg": strconv.Itoa(theta)},
		)
	case 2:
		// Ion mass m in 1e-26 kg (e.g. 2 to 45), q = k * 1.6e-19 C (k in 1..4), v in 10^5 m/s (2..25), B in mT (50..900)
		// r = (m*1e-26)*(v*1e5) / (qMul*1.6e-19 * B*1e-3) = (m * v) / (qMul * 1.6 * B) * 10 m -> in cm: * 1000
		m26 := randRange(2, 48)
		v5 := randRange(2, 30)
		bMt := randRange(80, 950)
		rCm := (float64(m26) * 1e-26) * (float64(v5) * 1e5) / (1.6e-19 * (float64(bMt) * 1e-3)) * 100.0
		ansStr := fmt2(rCm)
		return makeProblem("mag_lorentz_cyclotron", kp,
			fmt.Sprintf(`A singly charged ion ($q = 1.6 \times 10^{-19}\text{ C}$) of mass $%d \times 10^{-26}\text{ kg}$ enters a uniform %d mT magnetic field perpendicularly at speed $%d \times 10^5\text{ m/s}$. Compute its circular cyclotron orbit radius in centimeters (cm). Round to 2 decimal places.`, m26, bMt, v5),
			ansStr,
			fmt.Sprintf(`Setting $|q|vB = mv^2/r$ yields $r = mv/(|q|B) = (%d \times 10^{-26})(%d \times 10^5) / ((1.6 \times 10^{-19})(%d \times 10^{-3})) = %s$ cm.`, m26, v5, bMt, ansStr),
			physicsMeta{
				unit: "cm", dimension: "L",
				signConvention: "positive orbit radius for perpendicular injection",
				coordinates:    "circular orbit in plane perpendicular to uniform B",
				modelValidity:  "non-relativistic cyclotron motion (v << c)",
				limitingCase:   "r grows linearly with momentum mv and shrinks inversely with B",
			},
			map[string]string{"m_1e26kg": strconv.Itoa(m26), "B_mT": strconv.Itoa(bMt), "v_1e5ms": strconv.Itoa(v5)},
		)
	default:
		eKvm := randRange(12, 180)
		bMt := randRange(15, 250)
		// v = (eKvm * 1e3) / (bMt * 1e-3) = (eKvm/bMt) * 1e6 m/s -> in km/s: (eKvm/bMt) * 1000
		vKms := (float64(eKvm) * 1e3) / (float64(bMt) * 1e-3) / 1000.0
		ansStr := fmt2(vKms)
		return makeProblem("mag_lorentz_selector", kp,
			fmt.Sprintf(`A crossed-field velocity selector applies a uniform electric field of %d kV/m perpendicular to a uniform magnetic field of %d mT. Compute the speed of undeflected charged particles passing straight through the selector in km/s. Round to 2 decimal places.`, eKvm, bMt),
			ansStr,
			fmt.Sprintf(`Zero net Lorentz force requires $qE = qvB$, giving $v = E/B = (%d \times 10^3\text{ V/m}) / (%d \times 10^{-3}\text{ T}) = %s$ km/s, independent of $q$ and $m$.`, eKvm, bMt, ansStr),
			physicsMeta{
				unit: "km/s", dimension: "L T^-1",
				signConvention: "selected speed along E x B direction",
				coordinates:    "mutually orthogonal E, B and beam velocity v",
				modelValidity:  "crossed uniform fields with v = E/B < c",
				limitingCase:   "independent of particle charge sign or mass",
			},
			map[string]string{"E_kVm": strconv.Itoa(eKvm), "B_mT": strconv.Itoa(bMt)},
		)
	}
}

func genForceOnCurrents(kp int) generator.Problem {
	switch kp {
	case 1:
		curr := randRange(2, 40)
		lenCm := randRange(15, 95)
		bMt := randRange(25, 450)
		theta := randRange(15, 85)
		// F in mN = curr * (lenCm/100) * (bMt/1000) * sin * 1000 = curr * lenCm * bMt / 100 * sin
		fMn := float64(curr) * (float64(lenCm) / 100.0) * float64(bMt) * math.Sin(deg2rad(float64(theta)))
		ansStr := fmt2(fMn)
		return makeProblem("mag_curr_wire_force", kp,
			fmt.Sprintf(`A straight rigid wire of length %d cm carries steady current %d A through a uniform %d mT magnetic field at angle %d degrees to the field lines. Compute the magnitude of the magnetic force on the wire in millinewtons (mN). Round to 2 decimal places.`, lenCm, curr, bMt, theta),
			ansStr,
			fmt.Sprintf(`Applying $F = I L B \sin\theta = (%d\text{ A})(%s\text{ m})(%d \times 10^{-3}\text{ T})\sin(%d^\circ)$ gives $F = %s$ mN.`, curr, fmt2(float64(lenCm)/100.0), bMt, theta, ansStr),
			physicsMeta{
				unit: "mN", dimension: "M L T^-2",
				signConvention: "force direction follows I(L x B) right-hand rule",
				coordinates:    "straight wire segment at angle theta to uniform B",
				modelValidity:  "steady current in a uniform magnetic field",
				limitingCase:   "F = 0 when wire is parallel to B; F = I L B when perpendicular",
			},
			map[string]string{"L_cm": strconv.Itoa(lenCm), "I_A": strconv.Itoa(curr), "B_mT": strconv.Itoa(bMt), "theta_deg": strconv.Itoa(theta)},
		)
	case 2:
		turns := randRange(10, 80)
		curr := randRange(2, 25)
		areaCm2 := randRange(20, 250)
		bMt := randRange(40, 500)
		theta := randRange(15, 85)
		// tau in mN*m = turns * curr * (areaCm2*1e-4) * (bMt*1e-3) * sin * 1e3 = turns * curr * areaCm2 * bMt * 1e-4 * sin
		tauMnm := float64(turns*curr*areaCm2*bMt) * 1e-4 * math.Sin(deg2rad(float64(theta)))
		ansStr := fmt2(tauMnm)
		return makeProblem("mag_curr_loop_torque", kp,
			fmt.Sprintf(`A planar coil of %d turns and area %d $\text{cm}^2$ carries steady current %d A in a uniform %d mT magnetic field. The coil's area normal makes an angle of %d degrees with the field. Compute the magnitude of the magnetic torque on the coil in $\text{mN}\cdot\text{m}$. Round to 2 decimal places.`, turns, areaCm2, curr, bMt, theta),
			ansStr,
			fmt.Sprintf(`Magnetic torque is $\tau = N I A B \sin\theta = (%d)(%d\text{ A})(%d \times 10^{-4}\text{ m}^2)(%d \times 10^{-3}\text{ T})\sin(%d^\circ) = %s$ $\text{mN}\cdot\text{m}$.`, turns, curr, areaCm2, bMt, theta, ansStr),
			physicsMeta{
				unit: "mN m", dimension: "M L^2 T^-2",
				signConvention: "torque tau = mu x B rotates normal n-hat toward B",
				coordinates:    "angle theta between loop area normal and uniform field B",
				modelValidity:  "rigid planar current coil in uniform magnetic field",
				limitingCase:   "tau = 0 when normal aligns with B; peaks when loop plane is parallel to B",
			},
			map[string]string{"N": strconv.Itoa(turns), "A_cm2": strconv.Itoa(areaCm2), "I_A": strconv.Itoa(curr), "B_mT": strconv.Itoa(bMt), "theta_deg": strconv.Itoa(theta)},
		)
	default:
		i1 := randRange(4, 65)
		i2 := randRange(4, 65)
		dCm := randRange(2, 35)
		// F/L in uN/m = (mu0/(2*pi)) * i1 * i2 / (dCm*1e-2) * 1e6 = 2e-7 * i1 * i2 / dCm * 1e8 = 20 * i1 * i2 / dCm
		fPerL := 20.0 * float64(i1*i2) / float64(dCm)
		ansStr := fmt2(fPerL)
		return makeProblem("mag_curr_parallel_wires", kp,
			fmt.Sprintf(`Two long straight parallel wires separated by %d cm carry steady currents $I_1 = %d\text{ A}$ and $I_2 = %d\text{ A}$ in the same direction. Using $\mu_0/(2\pi) = 2 \times 10^{-7}\text{ T}\cdot\text{m/A}$, compute the magnitude of the attractive magnetic force per unit length between the wires in $\mu\text{N/m}$. Round to 2 decimal places.`, dCm, i1, i2),
			ansStr,
			fmt.Sprintf(`Applying $F/L = \mu_0 I_1 I_2 / (2\pi d) = (2 \times 10^{-7})(%d)(%d) / (%s\text{ m})$ gives %s $\mu\text{N/m}$.`, i1, i2, fmt2(float64(dCm)/100.0), ansStr),
			physicsMeta{
				unit: "uN/m", dimension: "M T^-2",
				signConvention: "attractive for parallel currents; repulsive for antiparallel currents",
				coordinates:    "perpendicular separation d between parallel infinite wires",
				modelValidity:  "wire length L >> d with steady currents in vacuum",
				limitingCase:   "force per length decays as 1/d",
			},
			map[string]string{"d_cm": strconv.Itoa(dCm), "I1_A": strconv.Itoa(i1), "I2_A": strconv.Itoa(i2)},
		)
	}
}

func genBiotSavart(kp int) generator.Problem {
	switch kp {
	case 1:
		curr := randRange(5, 140)
		rCm := randRange(2, 65)
		// B in uT = (2e-7 * curr / (rCm*1e-2)) * 1e6 = 20 * curr / rCm
		bUt := 20.0 * float64(curr) / float64(rCm)
		ansStr := fmt2(bUt)
		return makeProblem("mag_bs_straight_wire", kp,
			fmt.Sprintf(`A very long straight wire carries steady current %d A in vacuum. Using $\mu_0/(2\pi) = 2 \times 10^{-7}\text{ T}\cdot\text{m/A}$, compute the magnetic field magnitude at perpendicular distance %d cm from the wire in microteslas ($\mu\text{T}$). Round to 2 decimal places.`, curr, rCm),
			ansStr,
			fmt.Sprintf(`By the Biot-Savart law for an infinite wire, $B = \mu_0 I / (2\pi r) = (2 \times 10^{-7})(%d) / (%s\text{ m}) = %s$ $\mu\text{T}$.`, curr, fmt2(float64(rCm)/100.0), ansStr),
			physicsMeta{
				unit: "uT", dimension: "M T^-2 I^-1",
				signConvention: "azimuthal field direction given by right-hand grip rule around current",
				coordinates:    "cylindrical radial distance r from wire axis",
				modelValidity:  "long straight steady-current wire in vacuum (L >> r)",
				limitingCase:   "B decays as 1/r as r -> infinity",
			},
			map[string]string{"I_A": strconv.Itoa(curr), "r_cm": strconv.Itoa(rCm)},
		)
	case 2:
		curr := randRange(4, 60)
		rCm := randRange(5, 50)
		phiDeg := randRange(30, 330)
		// B in uT = (mu0 * I * phi_rad) / (4*pi*R) * 1e6 = 1e-7 * I * phi_rad / (rCm*1e-2) * 1e6 = 10 * I * phi_rad / rCm
		bUt := 10.0 * float64(curr) * deg2rad(float64(phiDeg)) / float64(rCm)
		ansStr := fmt2(bUt)
		return makeProblem("mag_bs_circular_arc", kp,
			fmt.Sprintf(`A circular wire arc of radius %d cm subtends a central angle of %d degrees and carries steady current %d A (with straight radial leads pointing away from the center). Using $\mu_0 = 4\pi \times 10^{-7}\text{ T}\cdot\text{m/A}$, compute the magnetic field magnitude at the center of curvature in $\mu\text{T}$. Round to 2 decimal places.`, rCm, phiDeg, curr),
			ansStr,
			fmt.Sprintf(`Radial leads contribute zero field at the center. Converting %d degrees to radians and applying $B = \mu_0 I \phi / (4\pi R)$ with $R = %s$ m gives $B = %s$ $\mu\text{T}$.`, phiDeg, fmt2(float64(rCm)/100.0), ansStr),
			physicsMeta{
				unit: "uT", dimension: "M T^-2 I^-1",
				signConvention: "field perpendicular to arc plane via right-hand curl rule",
				coordinates:    "center of curvature of circular arc of radius R",
				modelValidity:  "steady filamentary current arc in vacuum",
				limitingCase:   "reduces to full-loop center field mu_0 I / (2R) at phi = 360 degrees",
			},
			map[string]string{"R_cm": strconv.Itoa(rCm), "phi_deg": strconv.Itoa(phiDeg), "I_A": strconv.Itoa(curr)},
		)
	default:
		turns := randRange(4, 35)
		curr := randRange(2, 25)
		rCm := randRange(10, 55)
		zCm := randRange(5, 55)
		rM := float64(rCm) / 100.0
		zM := float64(zCm) / 100.0
		bUt := (float64(turns) * constMu0 * float64(curr) * rM * rM / (2.0 * math.Pow(zM*zM+rM*rM, 1.5))) * 1e6
		ansStr := fmt2(bUt)
		return makeProblem("mag_bs_loop_axis", kp,
			fmt.Sprintf(`A circular coil of %d tightly wound turns and radius %d cm carries steady current %d A in vacuum. Using $\mu_0 = 4\pi \times 10^{-7}\text{ T}\cdot\text{m/A}$, compute the axial magnetic field magnitude at distance $z = %d\text{ cm}$ along the symmetry axis in $\mu\text{T}$. Round to 2 decimal places.`, turns, rCm, curr, zCm),
			ansStr,
			fmt.Sprintf(`By Biot-Savart on the loop axis, $B_z = N \mu_0 I R^2 / (2(z^2 + R^2)^{3/2})$. Substituting $R = %s$ m and $z = %s$ m yields $B_z = %s$ $\mu\text{T}$.`, fmt2(rM), fmt2(zM), ansStr),
			physicsMeta{
				unit: "uT", dimension: "M T^-2 I^-1",
				signConvention: "axial field along loop normal given by right-hand rule",
				coordinates:    "cylindrical symmetry axis z perpendicular to coil plane",
				modelValidity:  "thin circular steady-current coil in vacuum",
				limitingCase:   "peaks at z = 0 as N mu_0 I/(2R); decays as dipole 1/z^3 for z >> R",
			},
			map[string]string{"N": strconv.Itoa(turns), "R_cm": strconv.Itoa(rCm), "I_A": strconv.Itoa(curr), "z_cm": strconv.Itoa(zCm)},
		)
	}
}

func genAmpereLaw(kp int) generator.Problem {
	switch kp {
	case 1:
		i1 := randRange(8, 85)
		i2 := randRange(4, 75)
		i3 := randRange(5, 65)
		if i1 == i2 {
			i1 += 6
		}
		// circulation = mu0 * (i1 - i2) in uT*m = 0.4 * pi * (i1 - i2)
		circ := constMu0 * float64(i1-i2) * 1e6
		ansStr := fmt2(circ)
		return makeProblem("mag_amp_circulation", kp,
			fmt.Sprintf(`An oriented closed Amperian loop encloses two long wires carrying steady currents $I_1 = %d\text{ A}$ in the positive right-hand direction and $I_2 = %d\text{ A}$ in the opposite direction, while a third wire carrying $I_3 = %d\text{ A}$ lies outside the loop. Using $\mu_0 = 4\pi \times 10^{-7}\text{ T}\cdot\text{m/A}$, compute the closed line integral $\oint \mathbf{B}\cdot d\mathbf{l}$ in $\mu\text{T}\cdot\text{m}$. Round to 2 decimal places.`, i1, i2, i3),
			ansStr,
			fmt.Sprintf(`Only enclosed currents contribute: $I_{\text{enc}} = %d - %d = %d$ A. Ampere's law gives $\oint \mathbf{B}\cdot d\mathbf{l} = \mu_0 I_{\text{enc}} = %s$ $\mu\text{T}\cdot\text{m}$.`, i1, i2, i1-i2, ansStr),
			physicsMeta{
				unit: "uT m", dimension: "M L T^-2 I^-1",
				signConvention: "currents piercing surface along right-hand normal are positive",
				coordinates:    "closed oriented Amperian contour in 3D space",
				modelValidity:  "steady magnetostatic currents (div J = 0)",
				limitingCase:   "external wire I_3 contributes zero net circulation",
			},
			map[string]string{"I1_A": strconv.Itoa(i1), "I2_A": strconv.Itoa(i2), "I3_A": strconv.Itoa(i3)},
		)
	case 2:
		rBigMm := randRange(12, 60)
		rSmallMm := randRange(2, rBigMm-2)
		curr := randRange(15, 160)
		// B in mT = mu0 * I * r / (2*pi*R^2) * 1e3 = 2e-7 * I * (r*1e-3) / (R*1e-3)^2 * 1e3 = 0.2 * I * r / R^2
		bMt := 0.2 * float64(curr*rSmallMm) / float64(rBigMm*rBigMm)
		ansStr := fmt2(bMt)
		return makeProblem("mag_amp_inside_wire", kp,
			fmt.Sprintf(`A long solid cylindrical conductor of radius %d mm carries uniform steady current %d A. Using $\mu_0/(2\pi) = 2 \times 10^{-7}\text{ T}\cdot\text{m/A}$, compute the magnetic field magnitude inside the wire at radial distance %d mm from the axis in milliteslas (mT). Round to 2 decimal places.`, rBigMm, curr, rSmallMm),
			ansStr,
			fmt.Sprintf(`Enclosed current is $I(r^2/R^2)$, so Ampere's law gives $B(r) = \mu_0 I r / (2\pi R^2) = (2 \times 10^{-7})(%d)(%d \times 10^{-3}) / (%d \times 10^{-3})^2 = %s$ mT.`, curr, rSmallMm, rBigMm, ansStr),
			physicsMeta{
				unit: "mT", dimension: "M T^-2 I^-1",
				signConvention: "azimuthal field following right-hand rule with current",
				coordinates:    "cylindrical radial coordinate r < R inside wire",
				modelValidity:  "uniform steady current density in long cylindrical conductor",
				limitingCase:   "B(0) = 0 on axis; matches exterior field at r = R",
			},
			map[string]string{"R_mm": strconv.Itoa(rBigMm), "I_A": strconv.Itoa(curr), "r_mm": strconv.Itoa(rSmallMm)},
		)
	default:
		turns := randRange(150, 950)
		lenCm := randRange(15, 85)
		curr := randRange(2, 30)
		// B in mT = mu0 * (turns / (lenCm/100)) * curr * 1e3
		bMt := constMu0 * (float64(turns) / (float64(lenCm) / 100.0)) * float64(curr) * 1e3
		ansStr := fmt2(bMt)
		return makeProblem("mag_amp_solenoid", kp,
			fmt.Sprintf(`A long air-core solenoid of length %d cm has %d uniformly wound turns and carries steady current %d A. Using $\mu_0 = 4\pi \times 10^{-7}\text{ T}\cdot\text{m/A}$, compute the uniform interior axial magnetic field magnitude in milliteslas (mT). Round to 2 decimal places.`, lenCm, turns, curr),
			ansStr,
			fmt.Sprintf(`Turn density is $n = N/L = %d / %s$ $\text{m}^{-1}$. Ampere's law gives $B = \mu_0 n I = %s$ mT.`, turns, fmt2(float64(lenCm)/100.0), ansStr),
			physicsMeta{
				unit: "mT", dimension: "M T^-2 I^-1",
				signConvention: "uniform axial field oriented by right-hand curl around windings",
				coordinates:    "interior axis of long solenoid (L >> R)",
				modelValidity:  "ideal long solenoid with negligible exterior field",
				limitingCase:   "field drops to half strength (1/2) mu_0 n I at open ends",
			},
			map[string]string{"L_cm": strconv.Itoa(lenCm), "N": strconv.Itoa(turns), "I_A": strconv.Itoa(curr)},
		)
	}
}

func genVectorPotential(kp int) generator.Problem {
	switch kp {
	case 1:
		ax := randNonZero(-20, 20)
		ay := randNonZero(-20, 20)
		bx := randRange(2, 20)
		by := randRange(2, 20)
		x0 := randRange(1, 8)
		y0 := randRange(1, 8)
		// A = (ax * y^2) x-hat + (ay * x^2 + bx * y) y-hat  -> B_z = dA_y/dx - dA_x/dy = 2*ay*x0 - 2*ax*y0
		bz := 2*ay*x0 - 2*ax*y0
		if bz == 0 {
			ay += 3
			bz = 2*ay*x0 - 2*ax*y0
		}
		ansStr := strconv.Itoa(bz)
		return makeProblem("mag_vecpot_curl", kp,
			fmt.Sprintf(`A magnetic vector potential in $\text{mT}\cdot\text{m}$ is given by $\mathbf{A}(x, y) = (%d y^2 + %d x)\,\hat{\mathbf{x}} + (%d x^2 + %d y)\,\hat{\mathbf{y}}$ (coordinates in meters). Compute the magnetic field component $B_z = (\nabla \times \mathbf{A})_z$ at $(%d\text{ m}, %d\text{ m})$ in milliteslas (mT). (enter an exact number)`, ax, bx, ay, by, x0, y0),
			ansStr,
			fmt.Sprintf(`Evaluating $B_z = \partial A_y/\partial x - \partial A_x/\partial y = 2(%d)x - 2(%d)y$ at $(%d, %d)$ gives $B_z = %s$ mT.`, ay, ax, x0, y0, ansStr),
			physicsMeta{
				unit: "mT", dimension: "M T^-2 I^-1",
				signConvention: "right-handed Cartesian curl B_z = dA_y/dx - dA_x/dy",
				coordinates:    "2D Cartesian xy-plane in meters",
				modelValidity:  "smooth magnetic vector potential with div B = 0 identically",
				limitingCase:   "purely longitudinal terms bx*x x-hat and by*y y-hat have zero curl",
			},
			map[string]string{"ax": strconv.Itoa(ax), "bx": strconv.Itoa(bx), "ay": strconv.Itoa(ay), "by": strconv.Itoa(by), "x0": strconv.Itoa(x0), "y0": strconv.Itoa(y0)},
		)
	case 2:
		rCm := randRange(8, 85)
		aPhi := randRange(5, 140) // mT*m
		// Phi_B = oint A dot dl = aPhi * 2*pi*(rCm/100) in mWb
		phiMwb := float64(aPhi) * 2.0 * math.Pi * (float64(rCm) / 100.0)
		ansStr := fmt2(phiMwb)
		return makeProblem("mag_vecpot_stokes_flux", kp,
			fmt.Sprintf(`Around a circular loop of radius %d cm centered on a long solenoid, the azimuthal magnetic vector potential has constant magnitude $A_\phi = %d\text{ mT}\cdot\text{m}$. Using Stokes' theorem $\Phi_B = \oint \mathbf{A}\cdot d\mathbf{l}$, compute the magnetic flux enclosed by the loop in milliwebers (mWb). Round to 2 decimal places.`, rCm, aPhi),
			ansStr,
			fmt.Sprintf(`Integrating constant $A_\phi$ around circumference $2\pi r$ with $r = %s$ m gives $\Phi_B = 2\pi r A_\phi = %s$ mWb.`, fmt2(float64(rCm)/100.0), ansStr),
			physicsMeta{
				unit: "mWb", dimension: "M L^2 T^-2 I^-1",
				signConvention: "positive flux paired with counterclockwise A_phi via right-hand rule",
				coordinates:    "circular contour of radius r centered on solenoid axis",
				modelValidity:  "Stokes theorem holds even where B = 0 outside the solenoid",
				limitingCase:   "A_phi decays as 1/r outside the solenoid so 2 pi r A_phi stays constant",
			},
			map[string]string{"r_cm": strconv.Itoa(rCm), "Aphi_mTm": strconv.Itoa(aPhi)},
		)
	default:
		bMt := randRange(12, 240)
		rCm := randRange(5, 95)
		// Symmetric Coulomb gauge A = (1/2) B x r -> A_phi = (1/2) B r in mT*m = 0.5 * bMt * (rCm/100)
		aPhi := 0.5 * float64(bMt) * (float64(rCm) / 100.0)
		ansStr := fmt2(aPhi)
		return makeProblem("mag_vecpot_uniform_gauge", kp,
			fmt.Sprintf(`A uniform magnetic field $\mathbf{B} = %d\hat{\mathbf{z}}\text{ mT}$ is represented in the symmetric Coulomb gauge $\mathbf{A} = \frac{1}{2}(\mathbf{B}\times\mathbf{r})$ satisfying $\nabla\cdot\mathbf{A} = 0$. Compute the magnitude of $\mathbf{A}$ at cylindrical radius $r = %d\text{ cm}$ in $\text{mT}\cdot\text{m}$. Round to 2 decimal places.`, bMt, rCm),
			ansStr,
			fmt.Sprintf(`In the symmetric Coulomb gauge, $|\mathbf{A}| = \frac{1}{2} B r = 0.5(%d\text{ mT})(%s\text{ m}) = %s$ $\text{mT}\cdot\text{m}$.`, bMt, fmt2(float64(rCm)/100.0), ansStr),
			physicsMeta{
				unit: "mT m", dimension: "M L T^-2 I^-1",
				signConvention: "azimuthal vector potential along +phi-hat for B along +z",
				coordinates:    "cylindrical radius r perpendicular to uniform field B",
				modelValidity:  "symmetric Coulomb gauge representation of uniform static B",
				limitingCase:   "A vanishes on the z-axis (r = 0) and satisfies div A = 0 everywhere",
			},
			map[string]string{"B_mT": strconv.Itoa(bMt), "r_cm": strconv.Itoa(rCm)},
		)
	}
}

func genMagneticDipoles(kp int) generator.Problem {
	switch kp {
	case 1:
		turns := randRange(5, 95)
		curr := randRange(2, 40)
		rCm := randRange(3, 35)
		rM := float64(rCm) / 100.0
		mVal := float64(turns*curr) * math.Pi * rM * rM
		ansStr := fmt2(mVal)
		return makeProblem("mag_dip_moment", kp,
			fmt.Sprintf(`A circular coil of %d turns and radius %d cm carries steady current %d A. Compute the magnitude of its magnetic dipole moment $m$ in $\text{A}\cdot\text{m}^2$. Round to 2 decimal places.`, turns, rCm, curr),
			ansStr,
			fmt.Sprintf(`Loop area is $A = \pi R^2 = \pi(%s\text{ m})^2$, so $m = N I A = (%d)(%d)\pi(%s)^2 = %s$ $\text{A}\cdot\text{m}^2$.`, fmt2(rM), turns, curr, fmt2(rM), ansStr),
			physicsMeta{
				unit: "A m^2", dimension: "I L^2",
				signConvention: "m points along right-hand normal to current circulation",
				coordinates:    "planar circular coil of radius R",
				modelValidity:  "steady filamentary current loop",
				limitingCase:   "m scales quadratically with radius R",
			},
			map[string]string{"N": strconv.Itoa(turns), "R_cm": strconv.Itoa(rCm), "I_A": strconv.Itoa(curr)},
		)
	case 2:
		m10 := randRange(12, 180) // m = m10/10 A*m^2 (1.2 to 18.0)
		mVal := float64(m10) / 10.0
		rCm := randRange(25, 95)
		rM := float64(rCm) / 100.0
		// B_axial in uT = (mu0/(4pi)) * 2*m / r^3 * 1e6 = 1e-7 * 2*m / r^3 * 1e6 = 0.2 * m / r^3
		bUt := 0.2 * mVal / (rM * rM * rM)
		ansStr := fmt2(bUt)
		return makeProblem("mag_dip_far_field", kp,
			fmt.Sprintf(`A small magnetic dipole of moment $m = %s\text{ A}\cdot\text{m}^2$ sits at the origin in vacuum. Using $\mu_0/(4\pi) = 10^{-7}\text{ T}\cdot\text{m/A}$, compute the on-axis far magnetic field magnitude at distance %d cm in $\mu\text{T}$. Round to 2 decimal places.`, fmt1(mVal), rCm),
			ansStr,
			fmt.Sprintf(`On the dipole axis ($\theta = 0$), $B_{\text{axial}} = (\mu_0/4\pi)(2m/r^3) = 10^{-7}(2 \times %s) / (%s)^3 = %s$ $\mu\text{T}$.`, fmt1(mVal), fmt2(rM), ansStr),
			physicsMeta{
				unit: "uT", dimension: "M T^-2 I^-1",
				signConvention: "axial field points parallel to dipole moment m",
				coordinates:    "axial distance r >> loop radius",
				modelValidity:  "far-field magnetic dipole approximation in vacuum",
				limitingCase:   "twice the equatorial field at equal distance; decays as 1/r^3",
			},
			map[string]string{"m_Am2": fmt1(mVal), "r_cm": strconv.Itoa(rCm)},
		)
	default:
		m10 := randRange(10, 150) // 1.0 to 15.0 A*m^2
		mVal := float64(m10) / 10.0
		bMt := randRange(25, 600)
		th1 := randRange(0, 60)
		th2 := randRange(th1+25, 180)
		// W in mJ = U(th2) - U(th1) = m * (bMt*1e-3) * (cos(th1) - cos(th2)) * 1e3 = m * bMt * (cos(th1) - cos(th2))
		workMj := mVal * float64(bMt) * (math.Cos(deg2rad(float64(th1))) - math.Cos(deg2rad(float64(th2))))
		ansStr := fmt2(workMj)
		return makeProblem("mag_dip_work", kp,
			fmt.Sprintf(`A magnetic dipole of moment $m = %s\text{ A}\cdot\text{m}^2$ sits in a uniform %d mT magnetic field. Compute the external work required to rotate the dipole from angle %d degrees to angle %d degrees relative to $\mathbf{B}$ in millijoules (mJ). Round to 2 decimal places.`, fmt1(mVal), bMt, th1, th2),
			ansStr,
			fmt.Sprintf(`From $U(\theta) = -m B \cos\theta$, external work is $W = U(%d^\circ) - U(%d^\circ) = m B (\cos %d^\circ - \cos %d^\circ) = %s$ mJ.`, th2, th1, th1, th2, ansStr),
			physicsMeta{
				unit: "mJ", dimension: "M L^2 T^-2",
				signConvention: "positive external work rotates dipole away from alignment with B",
				coordinates:    "polar angle theta between m and uniform B",
				modelValidity:  "rigid magnetic dipole in uniform static magnetic field",
				limitingCase:   "full spin flip from 0 to 180 degrees requires W = 2 m B",
			},
			map[string]string{"m_Am2": fmt1(mVal), "B_mT": strconv.Itoa(bMt), "theta1_deg": strconv.Itoa(th1), "theta2_deg": strconv.Itoa(th2)},
		)
	}
}

func genMagnetizationBound(kp int) generator.Problem {
	switch kp {
	case 1:
		mKam := randRange(10, 180) // kA/m
		theta := randRange(15, 85)
		kb := float64(mKam) * math.Sin(deg2rad(float64(theta)))
		ansStr := fmt2(kb)
		return makeProblem("mag_bound_kb", kp,
			fmt.Sprintf(`A uniformly magnetized permanent magnet has magnetization magnitude $M = %d\text{ kA/m}$ oriented at angle %d degrees to the outward unit normal $\hat{\mathbf{n}}$ of a flat boundary face. Compute the magnitude of the bound surface current density $K_b$ on that face in kA/m. Round to 2 decimal places.`, mKam, theta),
			ansStr,
			fmt.Sprintf(`Using $\mathbf{K}_b = \mathbf{M} \times \hat{\mathbf{n}}$, the magnitude is $K_b = M \sin\theta = (%d)\sin(%d^\circ) = %s$ kA/m.`, mKam, theta, ansStr),
			physicsMeta{
				unit: "kA/m", dimension: "I L^-1",
				signConvention: "right-hand cross product M x n-hat with outward normal",
				coordinates:    "angle theta between magnetization M and outward face normal",
				modelValidity:  "macroscopic magnetized boundary surface",
				limitingCase:   "K_b = 0 when M is perpendicular to face; K_b = M when parallel to face",
			},
			map[string]string{"M_kAm": strconv.Itoa(mKam), "theta_deg": strconv.Itoa(theta)},
		)
	case 2:
		kCoeff := randRange(10, 95) // kA/m^3
		sCm := randRange(2, 35)
		// M = k * s^2 phi-hat -> J_b,z = (1/s) d(s * k s^2)/ds = 3 k s in kA/m^2 = 3 * kCoeff * (sCm/100)
		jbz := 3.0 * float64(kCoeff) * (float64(sCm) / 100.0)
		ansStr := fmt2(jbz)
		return makeProblem("mag_bound_jb", kp,
			fmt.Sprintf(`A long cylindrical magnetic rod along the $z$-axis carries azimuthal magnetization $\mathbf{M}(s) = k s^2\,\hat{\boldsymbol{\phi}}$ with $k = %d\text{ kA/m}^3$ ($s$ in meters). Compute the axial bound volume current density $J_{b,z} = (\nabla \times \mathbf{M})_z$ at radius $s = %d\text{ cm}$ in $\text{kA/m}^2$. Round to 2 decimal places.`, kCoeff, sCm),
			ansStr,
			fmt.Sprintf(`In cylindrical coordinates, $J_{b,z} = \frac{1}{s}\frac{d(s M_\phi)}{ds} = 3 k s = 3(%d)(%s\text{ m}) = %s$ $\text{kA/m}^2$.`, kCoeff, fmt2(float64(sCm)/100.0), ansStr),
			physicsMeta{
				unit: "kA/m^2", dimension: "I L^-2",
				signConvention: "positive J_b,z along +z from cylindrical curl of azimuthal M",
				coordinates:    "cylindrical radial coordinate s in meters",
				modelValidity:  "smooth macroscopic magnetization inside cylinder",
				limitingCase:   "J_b = 0 on axis s = 0; net volume plus surface bound current sums to zero",
			},
			map[string]string{"k_kAm3": strconv.Itoa(kCoeff), "s_cm": strconv.Itoa(sCm)},
		)
	default:
		mKam := randRange(20, 220) // kA/m
		rCm := randRange(2, 18)
		lenCm := randRange(10, 65)
		rM := float64(rCm) / 100.0
		lM := float64(lenCm) / 100.0
		// m_tot = (mKam * 1e3) * pi * rM^2 * lM in A*m^2
		mTot := (float64(mKam) * 1e3) * math.Pi * rM * rM * lM
		ansStr := fmt2(mTot)
		return makeProblem("mag_bound_cyl_moment", kp,
			fmt.Sprintf(`A uniformly magnetized cylindrical bar magnet of radius %d cm and length %d cm has axial magnetization $M = %d\text{ kA/m}$. Compute the total magnetic dipole moment of the magnet in $\text{A}\cdot\text{m}^2$. Round to 2 decimal places.`, rCm, lenCm, mKam),
			ansStr,
			fmt.Sprintf(`Cylinder volume is $\mathcal{V} = \pi R^2 L = \pi(%s\text{ m})^2(%s\text{ m})$, giving $m_{\text{tot}} = M\mathcal{V} = %s$ $\text{A}\cdot\text{m}^2$.`, fmt2(rM), fmt2(lM), ansStr),
			physicsMeta{
				unit: "A m^2", dimension: "I L^2",
				signConvention: "total magnetic moment aligned with uniform axial magnetization",
				coordinates:    "cylindrical magnet of radius R and length L",
				modelValidity:  "uniformly magnetized rigid body",
				limitingCase:   "equivalent to solenoid surface current K_b = M around side wall",
			},
			map[string]string{"R_cm": strconv.Itoa(rCm), "L_cm": strconv.Itoa(lenCm), "M_kAm": strconv.Itoa(mKam)},
		)
	}
}

func genAuxiliaryFieldH(kp int) generator.Problem {
	switch kp {
	case 1:
		turns := randRange(120, 950)
		curr := randRange(2, 35)
		rCm := randRange(5, 45)
		hVal := float64(turns*curr) / (2.0 * math.Pi * (float64(rCm) / 100.0))
		ansStr := fmt2(hVal)
		return makeProblem("mag_h_toroid", kp,
			fmt.Sprintf(`A toroidal coil of %d turns and mean radius %d cm carries steady free current %d A around a linear magnetic core. Compute the magnitude of the auxiliary magnetic field $H$ at the mean radius in A/m. Round to 2 decimal places.`, turns, rCm, curr),
			ansStr,
			fmt.Sprintf(`By Ampere's law for free currents $\oint \mathbf{H}\cdot d\mathbf{l} = N I$, we have $H = N I / (2\pi r) = (%d)(%d) / (2\pi \times %s\text{ m}) = %s$ A/m.`, turns, curr, fmt2(float64(rCm)/100.0), ansStr),
			physicsMeta{
				unit: "A/m", dimension: "I L^-1",
				signConvention: "azimuthal H follows right-hand rule around windings",
				coordinates:    "toroidal centerline radius r",
				modelValidity:  "closely wound symmetric toroid (independent of linear core permeability)",
				limitingCase:   "H = 0 outside the toroidal winding",
			},
			map[string]string{"N": strconv.Itoa(turns), "r_cm": strconv.Itoa(rCm), "I_A": strconv.Itoa(curr)},
		)
	case 2:
		hAm := randRange(40, 850)
		mur := randRange(50, 950)
		// B in mT = mu0 * mur * H * 1e3
		bMt := constMu0 * float64(mur*hAm) * 1e3
		ansStr := fmt2(bMt)
		return makeProblem("mag_h_linear_b", kp,
			fmt.Sprintf(`Inside a linear isotropic magnetic core of relative permeability $\mu_r = %d$, the auxiliary magnetic field has magnitude $H = %d\text{ A/m}$. Using $\mu_0 = 4\pi \times 10^{-7}\text{ T}\cdot\text{m/A}$, compute the total magnetic field $B$ in milliteslas (mT). Round to 2 decimal places.`, mur, hAm),
			ansStr,
			fmt.Sprintf(`In a linear isotropic medium, $B = \mu_0 \mu_r H = (4\pi \times 10^{-7})(%d)(%d) = %s$ mT.`, mur, hAm, ansStr),
			physicsMeta{
				unit: "mT", dimension: "M T^-2 I^-1",
				signConvention: "B aligns parallel to H for positive permeability",
				coordinates:    "interior of uniform linear magnetic core",
				modelValidity:  "linear isotropic magnetic medium below saturation",
				limitingCase:   "reduces to B = mu_0 H in vacuum (mu_r = 1)",
			},
			map[string]string{"mu_r": strconv.Itoa(mur), "H_Am": strconv.Itoa(hAm)},
		)
	default:
		hAm := randRange(50, 950)
		mur := randRange(12, 350)
		// M in kA/m = (mur - 1) * H / 1000
		mKam := float64((mur-1)*hAm) / 1000.0
		ansStr := fmt2(mKam)
		return makeProblem("mag_h_magnetization", kp,
			fmt.Sprintf(`A linear soft magnetic material of relative permeability $\mu_r = %d$ experiences an interior auxiliary field $H = %d\text{ A/m}$. Compute the induced magnetization magnitude $M$ in kA/m. Round to 2 decimal places.`, mur, hAm),
			ansStr,
			fmt.Sprintf(`Magnetic susceptibility is $\chi_m = \mu_r - 1 = %d$, so $M = \chi_m H = (%d)(%d\text{ A/m}) = %s$ kA/m.`, mur-1, mur-1, hAm, ansStr),
			physicsMeta{
				unit: "kA/m", dimension: "I L^-1",
				signConvention: "M = (mu_r - 1) H aligns with H for mu_r > 1",
				coordinates:    "interior of linear isotropic magnetic medium",
				modelValidity:  "linear susceptibility regime M = chi_m H",
				limitingCase:   "M = 0 in vacuum where mu_r = 1",
			},
			map[string]string{"mu_r": strconv.Itoa(mur), "H_Am": strconv.Itoa(hAm)},
		)
	}
}

func genMagneticBoundary(kp int) generator.Problem {
	switch kp {
	case 1:
		mu1 := randRange(1, 12)
		mu2 := randRange(2, 25)
		if mu2 == mu1 {
			mu2++
		}
		h1n := randRange(40, 450)
		h2n := float64(h1n*mu1) / float64(mu2)
		ansStr := fmt2(h2n)
		return makeProblem("mag_bc_normal_h", kp,
			fmt.Sprintf(`A magnetic field crosses a flat boundary from medium 1 ($\mu_{r1} = %d$) into medium 2 ($\mu_{r2} = %d$). If the normal auxiliary field component in medium 1 is $H_{1\perp} = %d\text{ A/m}$, compute the normal component $H_{2\perp}$ in medium 2 in A/m. Round to 2 decimal places.`, mu1, mu2, h1n),
			ansStr,
			fmt.Sprintf(`Continuity of $B_\perp$ requires $\mu_{r2} H_{2\perp} = \mu_{r1} H_{1\perp}$, giving $H_{2\perp} = (%d/%d)(%d) = %s$ A/m.`, mu1, mu2, h1n, ansStr),
			physicsMeta{
				unit: "A/m", dimension: "I L^-1",
				signConvention: "normal component along unit normal from medium 1 to medium 2",
				coordinates:    "normal axis across planar magnetic boundary",
				modelValidity:  "linear magnetic media obeying div B = 0",
				limitingCase:   "H_2perp = H_1perp when mu_r1 = mu_r2",
			},
			map[string]string{"mur1": strconv.Itoa(mu1), "mur2": strconv.Itoa(mu2), "H1n_Am": strconv.Itoa(h1n)},
		)
	case 2:
		mu1 := randRange(1, 8)
		mu2 := randRange(2, 16)
		if mu2 == mu1 {
			mu2++
		}
		b1n := randRange(20, 220) // mT
		b1t := randRange(10, 120) // mT
		b2n := float64(b1n)
		b2t := float64(b1t*mu2) / float64(mu1)
		b2 := math.Hypot(b2n, b2t)
		ansStr := fmt2(b2)
		return makeProblem("mag_bc_total_b", kp,
			fmt.Sprintf(`At a free-current-free flat interface from medium 1 ($\mu_{r1} = %d$) into medium 2 ($\mu_{r2} = %d$), the magnetic field in medium 1 has normal component $B_{1\perp} = %d\text{ mT}$ and tangential component $B_{1\parallel} = %d\text{ mT}$. Compute the total magnetic field magnitude $B_2$ in medium 2 in milliteslas (mT). Round to 2 decimal places.`, mu1, mu2, b1n, b1t),
			ansStr,
			fmt.Sprintf(`Continuity of $B_\perp$ gives $B_{2\perp} = %d$ mT, and continuity of $H_\parallel$ ($\mathbf{K}_f = \mathbf{0}$) gives $B_{2\parallel} = (\mu_{r2}/\mu_{r1})B_{1\parallel} = %s$ mT. Thus $B_2 = \sqrt{B_{2\perp}^2 + B_{2\parallel}^2} = %s$ mT.`, b1n, fmt2(b2t), ansStr),
			physicsMeta{
				unit: "mT", dimension: "M T^-2 I^-1",
				signConvention: "positive resultant magnitude from orthogonal boundary components",
				coordinates:    "normal and tangential axes at planar magnetic interface",
				modelValidity:  "linear isotropic media with zero free surface current K_f = 0",
				limitingCase:   "B_2 = B_1 when mu_r1 = mu_r2",
			},
			map[string]string{"mur1": strconv.Itoa(mu1), "mur2": strconv.Itoa(mu2), "B1n_mT": strconv.Itoa(b1n), "B1t_mT": strconv.Itoa(b1t)},
		)
	default:
		mu1 := randRange(1, 8)
		mu2 := randRange(2, 18)
		if mu2 == mu1 {
			mu2++
		}
		th1 := randRange(10, 65)
		th2 := math.Atan(float64(mu2)/float64(mu1)*math.Tan(deg2rad(float64(th1)))) * 180.0 / math.Pi
		ansStr := fmt2(th2)
		return makeProblem("mag_bc_refraction", kp,
			fmt.Sprintf(`Magnetic field lines cross a free-current-free flat boundary from medium 1 ($\mu_{r1} = %d$) into medium 2 ($\mu_{r2} = %d$), entering at angle $\theta_1 = %d\text{ degrees}$ from the interface normal. Compute the refracted angle $\theta_2$ from the normal in medium 2 in degrees. Round to 2 decimal places.`, mu1, mu2, th1),
			ansStr,
			fmt.Sprintf(`The magnetostatic refraction law $\tan\theta_2 = (\mu_{r2}/\mu_{r1})\tan\theta_1 = (%d/%d)\tan(%d^\circ)$ yields $\theta_2 = %s$ degrees.`, mu2, mu1, th1, ansStr),
			physicsMeta{
				unit: "deg", dimension: "1",
				signConvention: "angles measured from interface normal in [0, 90) degrees",
				coordinates:    "normal axis of planar interface between magnetic media",
				modelValidity:  "current-free interface between linear isotropic magnetic media",
				limitingCase:   "theta_2 -> 90 degrees as mu_r2/mu_r1 -> infinity (flux guiding)",
			},
			map[string]string{"mur1": strconv.Itoa(mu1), "mur2": strconv.Itoa(mu2), "theta1_deg": strconv.Itoa(th1)},
		)
	}
}

func genFerromagnetism(kp int) generator.Problem {
	switch kp {
	case 1:
		// Curie law: chi_m = C / T, M = (C / T) H
		c10 := randRange(5, 85) // C_C = c10/10 K (0.5 to 8.5 K)
		curieC := float64(c10) / 10.0
		tempK := randRange(50, 380)
		hKam := randRange(20, 400) // kA/m -> M in A/m = (curieC / tempK) * hKam * 1000
		mAm := (curieC / float64(tempK)) * float64(hKam) * 1000.0
		ansStr := fmt2(mAm)
		return makeProblem("mag_ferro_curie", kp,
			fmt.Sprintf(`A dilute paramagnetic salt with Curie constant $C = %s\text{ K}$ is held at absolute temperature %d K in an applied auxiliary magnetic field $H = %d\text{ kA/m}$. Using Curie's law, compute the induced magnetization $M$ in A/m. Round to 2 decimal places.`, fmt1(curieC), tempK, hKam),
			ansStr,
			fmt.Sprintf(`Curie's law gives $\chi_m = C/T = %s / %d$ and $M = \chi_m H = (%s/%d)(%d \times 10^3\text{ A/m}) = %s$ A/m.`, fmt1(curieC), tempK, fmt1(curieC), tempK, hKam, ansStr),
			physicsMeta{
				unit: "A/m", dimension: "I L^-1",
				signConvention: "positive M aligned with applied H for paramagnetic response",
				coordinates:    "uniform applied magnetic field in weak-field thermal equilibrium",
				modelValidity:  "weak-field Curie regime m B << k_B T above any ordering temperature",
				limitingCase:   "M -> 0 as T -> infinity; saturates instead of diverging as T -> 0",
			},
			map[string]string{"C_K": fmt1(curieC), "T_K": strconv.Itoa(tempK), "H_kAm": strconv.Itoa(hKam)},
		)
	case 2:
		turns := randRange(100, 600)
		curr10 := randRange(5, 45) // 0.5 to 4.5 A
		curr := float64(curr10) / 10.0
		lenCm := randRange(25, 95)
		mur := randRange(200, 1500)
		areaCm2 := randRange(2, 25)
		// Phi_B in mWb = mu0 * mur * turns * curr * (areaCm2*1e-4) / (lenCm*1e-2) * 1e3
		phiMwb := constMu0 * float64(mur*turns) * curr * (float64(areaCm2) * 1e-4) / (float64(lenCm) * 1e-2) * 1e3
		ansStr := fmt2(phiMwb)
		return makeProblem("mag_ferro_core_flux", kp,
			fmt.Sprintf(`A closed soft-iron toroidal core of mean path length %d cm, cross-sectional area %d $\text{cm}^2$ and effective relative permeability $\mu_r = %d$ is wound with %d turns carrying %s A. Using $\mu_0 = 4\pi \times 10^{-7}\text{ T}\cdot\text{m/A}$, compute the total magnetic flux $\Phi_B$ in the core in milliwebers (mWb). Round to 2 decimal places.`, lenCm, areaCm2, mur, turns, fmt1(curr)),
			ansStr,
			fmt.Sprintf(`Core magnetic field is $B = \mu_0 \mu_r N I / \ell$, so $\Phi_B = B A = \mu_0 \mu_r N I A / \ell = %s$ mWb.`, ansStr),
			physicsMeta{
				unit: "mWb", dimension: "M L^2 T^-2 I^-1",
				signConvention: "positive flux circulating around closed ferromagnetic core",
				coordinates:    "closed toroidal magnetic circuit of mean length l",
				modelValidity:  "linear unsaturated operating point of soft ferromagnetic core",
				limitingCase:   "flux scales directly with mu_r until domain saturation sets in",
			},
			map[string]string{"l_cm": strconv.Itoa(lenCm), "A_cm2": strconv.Itoa(areaCm2), "mu_r": strconv.Itoa(mur), "N": strconv.Itoa(turns), "I_A": fmt1(curr)},
		)
	default:
		lenCm := randRange(20, 80)
		mur := randRange(400, 2000)
		gMm10 := randRange(5, 45) // 0.5 to 4.5 mm
		gMm := float64(gMm10) / 10.0
		turns := randRange(120, 500)
		curr10 := randRange(10, 50) // 1.0 to 5.0 A
		curr := float64(curr10) / 10.0
		// l_eff = (lenCm*1e-2)/mur + gMm*1e-3; B_gap = mu0 * turns * curr / l_eff in mT
		lEff := (float64(lenCm)*1e-2)/float64(mur) + gMm*1e-3
		bGapMt := constMu0 * float64(turns) * curr / lEff * 1e3
		ansStr := fmt2(bGapMt)
		return makeProblem("mag_ferro_air_gap", kp,
			fmt.Sprintf(`A ferromagnetic core of mean core length %d cm and $\mu_r = %d$ has a narrow air gap of length %s mm and is wound with %d turns carrying %s A. Neglecting fringing and using $\mu_0 = 4\pi \times 10^{-7}\text{ T}\cdot\text{m/A}$, compute the magnetic field $B$ inside the air gap in milliteslas (mT). Round to 2 decimal places.`, lenCm, mur, fmt1(gMm), turns, fmt1(curr)),
			ansStr,
			fmt.Sprintf(`From magnetic circuit reluctance, $B = \mu_0 N I / (\ell_c / \mu_r + g)$ with effective air length $\ell_{\text{eff}} = %s$ mm, giving $B = %s$ mT.`, fmt2(lEff*1e3), ansStr),
			physicsMeta{
				unit: "mT", dimension: "M T^-2 I^-1",
				signConvention: "uniform magnetic field across narrow air gap",
				coordinates:    "series magnetic circuit of core plus air gap",
				modelValidity:  "narrow air gap g << sqrt(A) with negligible fringing and linear core",
				limitingCase:   "gap dominates when g >> l_c / mu_r; reduces to closed core as g -> 0",
			},
			map[string]string{"lc_cm": strconv.Itoa(lenCm), "mu_r": strconv.Itoa(mur), "g_mm": fmt1(gMm), "N": strconv.Itoa(turns), "I_A": fmt1(curr)},
		)
	}
}
