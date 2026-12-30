package electromagnetism

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func electrodynamicsConcepts() []emGen {
	return []emGen{
		{id: "em.edyn.faraday_law", label: "Faraday's law of electromagnetic induction", gen: genFaradayLaw},
		{id: "em.edyn.lenz_motional", label: "Lenz's law and motional EMF", gen: genLenzMotional},
		{id: "em.edyn.self_inductance", label: "Self-inductance and magnetic field energy", gen: genSelfInductance},
		{id: "em.edyn.mutual_inductance", label: "Mutual inductance and coupled transformers", gen: genMutualInductance},
		{id: "em.edyn.displacement_current", label: "Maxwell's displacement current", gen: genDisplacementCurrent},
		{id: "em.edyn.maxwell_differential", label: "Maxwell equations in differential form", gen: genMaxwellDifferential},
		{id: "em.edyn.maxwell_integral", label: "Maxwell equations in integral form and media", gen: genMaxwellIntegral},
		{id: "em.edyn.poynting_theorem", label: "Poynting vector and electromagnetic energy balance", gen: genPoyntingTheorem},
		{id: "em.edyn.em_momentum", label: "Electromagnetic momentum and Maxwell stress tensor", gen: genEmMomentum},
		{id: "em.edyn.gauge_potentials", label: "Electrodynamic potentials and Lorenz gauge", gen: genGaugePotentials},
	}
}

func genFaradayLaw(kp int) generator.Problem {
	switch kp {
	case 1:
		turns := randRange(5, 65)
		bMt := randRange(25, 650)
		areaCm2 := randRange(15, 250)
		theta := randRange(10, 75)
		// N * Phi_B in mWb = turns * (bMt*1e-3) * (areaCm2*1e-4) * cos * 1e3 = turns * bMt * areaCm2 * 1e-4 * cos
		linkage := float64(turns*bMt*areaCm2) * 1e-4 * math.Cos(deg2rad(float64(theta)))
		ansStr := fmt2(linkage)
		return makeProblem("edyn_faraday_flux", kp,
			fmt.Sprintf(`A flat coil of %d tightly wound turns and area %d $\text{cm}^2$ sits in a uniform %d mT magnetic field with its area normal tilted %d degrees from $\mathbf{B}$. Compute the total magnetic flux linkage $N\Phi_B$ in milliwebers (mWb). Round to 2 decimal places.`, turns, areaCm2, bMt, theta),
			ansStr,
			fmt.Sprintf(`Magnetic flux linkage is $N\Phi_B = N B A \cos\theta = (%d)(%d \times 10^{-3}\text{ T})(%d \times 10^{-4}\text{ m}^2)\cos(%d^\circ) = %s$ mWb.`, turns, bMt, areaCm2, theta, ansStr),
			physicsMeta{
				unit: "mWb", dimension: "M L^2 T^-2 I^-1",
				signConvention: "positive flux when B aligns within 90 degrees of right-hand loop normal",
				coordinates:    "angle theta between uniform B and flat coil normal",
				modelValidity:  "uniform magnetic field over a planar multi-turn coil",
				limitingCase:   "flux vanishes at theta = 90 degrees and peaks at theta = 0",
			},
			map[string]string{"N": strconv.Itoa(turns), "A_cm2": strconv.Itoa(areaCm2), "B_mT": strconv.Itoa(bMt), "theta_deg": strconv.Itoa(theta)},
		)
	case 2:
		turns := randRange(10, 120)
		areaCm2 := randRange(20, 300)
		dbDt10 := randRange(5, 95) // 0.5 to 9.5 T/s
		dbDt := float64(dbDt10) / 10.0
		// |EMF| = turns * (areaCm2*1e-4) * dbDt in V
		emf := float64(turns) * (float64(areaCm2) * 1e-4) * dbDt
		ansStr := fmt2(emf)
		return makeProblem("edyn_faraday_emf", kp,
			fmt.Sprintf(`A stationary planar coil of %d turns and area %d $\text{cm}^2$ lies perpendicular to a uniform magnetic field ramping steadily at %s T/s. Compute the magnitude of the induced EMF in volts. Round to 2 decimal places.`, turns, areaCm2, fmt1(dbDt)),
			ansStr,
			fmt.Sprintf(`Faraday's law gives $|\mathcal{E}| = N A |dB/dt| = (%d)(%d \times 10^{-4}\text{ m}^2)(%s\text{ T/s}) = %s$ V.`, turns, areaCm2, fmt1(dbDt), ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "magnitude of induced EMF (sign opposes flux change by Lenz's law)",
				coordinates:    "coil normal parallel to ramping uniform field B(t)",
				modelValidity:  "quasistatic Faraday induction with negligible self-inductance reaction",
				limitingCase:   "EMF = 0 whenever dB/dt = 0 regardless of how large static B is",
			},
			map[string]string{"N": strconv.Itoa(turns), "A_cm2": strconv.Itoa(areaCm2), "dBdt_Ts": fmt1(dbDt)},
		)
	default:
		rSolCm := randRange(8, 30)
		rObsCm := randRange(rSolCm+5, 85)
		dbDt10 := randRange(10, 150) // 1.0 to 15.0 T/s
		dbDt := float64(dbDt10) / 10.0
		// Outside solenoid: E = (R^2 / (2 r)) |dB/dt| in mV/m = (rSolCm^2 / (2*rObsCm)) * 1e-2 * dbDt * 1e3 = 5 * rSolCm^2 * dbDt / rObsCm
		eMvm := (float64(rSolCm*rSolCm) * 1e-4 / (2.0 * float64(rObsCm) * 1e-2)) * dbDt * 1e3
		ansStr := fmt2(eMvm)
		return makeProblem("edyn_faraday_solenoid_e", kp,
			fmt.Sprintf(`A long cylindrical solenoid of radius $R = %d\text{ cm}$ has an axial magnetic field ramping at %s T/s. Compute the magnitude of the induced azimuthal electric field outside the solenoid at radial distance $r = %d\text{ cm}$ in mV/m. Round to 2 decimal places.`, rSolCm, fmt1(dbDt), rObsCm),
			ansStr,
			fmt.Sprintf(`Applying $\oint \mathbf{E}\cdot d\mathbf{l} = -d\Phi_B/dt$ to radius $r > R$ gives $E(2\pi r) = \pi R^2 |dB/dt|$, so $E = R^2 |dB/dt| / (2r) = %s$ mV/m.`, ansStr),
			physicsMeta{
				unit: "mV/m", dimension: "M L T^-3 I^-1",
				signConvention: "azimuthal non-conservative electric field opposing flux increase",
				coordinates:    "cylindrical radius r > R outside long solenoid",
				modelValidity:  "quasistatic long solenoid with negligible exterior magnetic field",
				limitingCase:   "decays as 1/r outside R despite B = 0 locally",
			},
			map[string]string{"R_cm": strconv.Itoa(rSolCm), "dBdt_Ts": fmt1(dbDt), "r_cm": strconv.Itoa(rObsCm)},
		)
	}
}

func genLenzMotional(kp int) generator.Problem {
	switch kp {
	case 1:
		bMt := randRange(40, 850)
		lenCm := randRange(15, 95)
		speed10 := randRange(12, 95) // 1.2 to 9.5 m/s
		speed := float64(speed10) / 10.0
		emf := (float64(bMt) * 1e-3) * (float64(lenCm) * 1e-2) * speed
		ansStr := fmt2(emf)
		return makeProblem("edyn_lenz_motional_emf", kp,
			fmt.Sprintf(`A straight metal rod of length %d cm slides at constant speed %s m/s perpendicular to both its length and a uniform %d mT magnetic field. Compute the motional EMF developed between its ends in volts. Round to 2 decimal places.`, lenCm, fmt1(speed), bMt),
			ansStr,
			fmt.Sprintf(`Motional EMF is $\mathcal{E} = B L v = (%d \times 10^{-3}\text{ T})(%s\text{ m})(%s\text{ m/s}) = %s$ V.`, bMt, fmt2(float64(lenCm)/100.0), fmt1(speed), ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "positive terminal lies at the v x B end of the sliding rod",
				coordinates:    "mutually perpendicular rod axis L, velocity v and field B",
				modelValidity:  "non-relativistic rigid conductor moving through uniform static B",
				limitingCase:   "EMF = 0 when v = 0 or when rod moves parallel to B",
			},
			map[string]string{"L_cm": strconv.Itoa(lenCm), "v_ms": fmt1(speed), "B_mT": strconv.Itoa(bMt)},
		)
	case 2:
		bMt := randRange(100, 900)
		lenCm := randRange(20, 95)
		speed10 := randRange(15, 85)
		speed := float64(speed10) / 10.0
		res := randRange(2, 35)
		bT := float64(bMt) * 1e-3
		lM := float64(lenCm) * 1e-2
		// F_brake in mN = B^2 L^2 v / R * 1e3
		fMn := (bT * bT * lM * lM * speed / float64(res)) * 1e3
		ansStr := fmt2(fMn)
		return makeProblem("edyn_lenz_braking", kp,
			fmt.Sprintf(`A conducting rod of length %d cm slides at constant speed %s m/s along frictionless parallel rails connected by a %d $\Omega$ resistor inside a perpendicular %d mT magnetic field. Compute the magnitude of the Lenz magnetic braking force opposing its motion in millinewtons (mN). Round to 2 decimal places.`, lenCm, fmt1(speed), res, bMt),
			ansStr,
			fmt.Sprintf(`Induced current is $I = B L v / R$, producing magnetic braking force $F_{\text{brake}} = I L B = B^2 L^2 v / R = %s$ mN.`, ansStr),
			physicsMeta{
				unit: "mN", dimension: "M L T^-2",
				signConvention: "braking force strictly opposes rod velocity v by Lenz's law",
				coordinates:    "1D rail motion perpendicular to uniform B",
				modelValidity:  "zero-inductance rail loop with total resistance R",
				limitingCase:   "F_brake -> 0 as R -> infinity (open circuit); mechanical power F v = I^2 R",
			},
			map[string]string{"L_cm": strconv.Itoa(lenCm), "v_ms": fmt1(speed), "R_ohm": strconv.Itoa(res), "B_mT": strconv.Itoa(bMt)},
		)
	default:
		turns := randRange(15, 120)
		bMt := randRange(40, 650)
		areaCm2 := randRange(25, 250)
		omega := randRange(20, 220)
		emfMax := float64(turns) * (float64(bMt) * 1e-3) * (float64(areaCm2) * 1e-4) * float64(omega)
		ansStr := fmt2(emfMax)
		return makeProblem("edyn_lenz_generator", kp,
			fmt.Sprintf(`An AC generator coil with %d turns and area %d $\text{cm}^2$ rotates at angular speed %d rad/s about an axis perpendicular to a uniform %d mT magnetic field. Compute the peak induced EMF $\mathcal{E}_{\max}$ in volts. Round to 2 decimal places.`, turns, areaCm2, omega, bMt),
			ansStr,
			fmt.Sprintf(`Differentiating $\Phi_B(t) = B A \cos(\omega t)$ yields peak EMF $\mathcal{E}_{\max} = N B A \omega = (%d)(%d \times 10^{-3})(%d \times 10^{-4})(%d) = %s$ V.`, turns, bMt, areaCm2, omega, ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "peak amplitude of alternating sinusoidal EMF",
				coordinates:    "rotation axis perpendicular to uniform magnetic field B",
				modelValidity:  "ideal unloaded rotating generator coil",
				limitingCase:   "EMF_max scales linearly with omega and vanishes when rotation stops",
			},
			map[string]string{"N": strconv.Itoa(turns), "A_cm2": strconv.Itoa(areaCm2), "omega_rads": strconv.Itoa(omega), "B_mT": strconv.Itoa(bMt)},
		)
	}
}

func genSelfInductance(kp int) generator.Problem {
	switch kp {
	case 1:
		turns := randRange(200, 1200)
		areaCm2 := randRange(10, 90)
		lenCm := randRange(15, 75)
		// L in mH = mu0 * N^2 * (areaCm2*1e-4) / (lenCm*1e-2) * 1e3
		lMh := constMu0 * float64(turns*turns) * (float64(areaCm2) * 1e-4) / (float64(lenCm) * 1e-2) * 1e3
		ansStr := fmt2(lMh)
		return makeProblem("edyn_self_solenoid_l", kp,
			fmt.Sprintf(`A long air-core solenoid of length %d cm and cross-sectional area %d $\text{cm}^2$ has %d uniformly wound turns. Using $\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$, compute its self-inductance $L$ in millihenries (mH). Round to 2 decimal places.`, lenCm, areaCm2, turns),
			ansStr,
			fmt.Sprintf(`Solenoid self-inductance is $L = \mu_0 N^2 A / \ell = (4\pi \times 10^{-7})(%d)^2(%d \times 10^{-4}) / (%s\text{ m}) = %s$ mH.`, turns, areaCm2, fmt2(float64(lenCm)/100.0), ansStr),
			physicsMeta{
				unit: "mH", dimension: "M L^2 T^-2 I^-2",
				signConvention: "inductance L > 0 depends purely on geometry and core permeability",
				coordinates:    "long cylindrical solenoid of length l and area A",
				modelValidity:  "long air-core solenoid with negligible end fringing",
				limitingCase:   "L scales quadratically with turn count N^2",
			},
			map[string]string{"l_cm": strconv.Itoa(lenCm), "A_cm2": strconv.Itoa(areaCm2), "N": strconv.Itoa(turns)},
		)
	case 2:
		lMh := randRange(10, 240)
		curr10 := randRange(15, 95) // 1.5 to 9.5 A
		curr := float64(curr10) / 10.0
		// U_B in mJ = 0.5 * L_mH * I^2
		uMj := 0.5 * float64(lMh) * curr * curr
		ansStr := fmt2(uMj)
		return makeProblem("edyn_self_energy", kp,
			fmt.Sprintf(`An inductor of self-inductance $L = %d\text{ mH}$ carries a steady current of %s A. Compute the magnetic energy $U_B$ stored in the inductor in millijoules (mJ). Round to 2 decimal places.`, lMh, fmt1(curr)),
			ansStr,
			fmt.Sprintf(`Stored magnetic energy is $U_B = \frac{1}{2} L I^2 = 0.5(%d\text{ mH})(%s\text{ A})^2 = %s$ mJ.`, lMh, fmt1(curr), ansStr),
			physicsMeta{
				unit: "mJ", dimension: "M L^2 T^-2",
				signConvention: "magnetic stored energy U_B >= 0",
				coordinates:    "lumped linear inductor carrying steady current I",
				modelValidity:  "linear constant-inductance coil below core saturation",
				limitingCase:   "U_B scales quadratically with I and vanishes at I = 0",
			},
			map[string]string{"L_mH": strconv.Itoa(lMh), "I_A": fmt1(curr)},
		)
	default:
		bMt := randRange(50, 950)
		volL := randRange(2, 45) // liters = 1e-3 m^3
		bT := float64(bMt) * 1e-3
		// U_B in J = (B^2 / (2 mu0)) * (volL * 1e-3)
		uJ := (bT * bT / (2.0 * constMu0)) * (float64(volL) * 1e-3)
		ansStr := fmt2(uJ)
		return makeProblem("edyn_self_field_energy", kp,
			fmt.Sprintf(`A uniform magnetic field of magnitude %d mT fills an evacuated superconducting magnet bore of volume %d L ($%d \times 10^{-3}\text{ m}^3$). Using $\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$, compute the total magnetic field energy stored in that volume in joules. Round to 2 decimal places.`, bMt, volL, volL),
			ansStr,
			fmt.Sprintf(`Vacuum magnetic energy density is $u_B = B^2 / (2\mu_0)$. Multiplying by volume $\mathcal{V} = %d \times 10^{-3}$ $\text{m}^3$ gives $U_B = %s$ J.`, volL, ansStr),
			physicsMeta{
				unit: "J", dimension: "M L^2 T^-2",
				signConvention: "positive volumetric magnetic field energy",
				coordinates:    "uniform magnetic field region of volume V in vacuum",
				modelValidity:  "vacuum magnetostatics",
				limitingCase:   "u_B scales as B^2 and vanishes when B = 0",
			},
			map[string]string{"B_mT": strconv.Itoa(bMt), "V_L": strconv.Itoa(volL)},
		)
	}
}

func genMutualInductance(kp int) generator.Problem {
	switch kp {
	case 1:
		l1 := randRange(10, 140)
		l2 := randRange(10, 140)
		kPct := randRange(25, 98) // k = kPct/100
		k := float64(kPct) / 100.0
		mMh := k * math.Sqrt(float64(l1*l2))
		ansStr := fmt2(mMh)
		return makeProblem("edyn_mut_coupling", kp,
			fmt.Sprintf(`Two coupled coils have self-inductances $L_1 = %d\text{ mH}$ and $L_2 = %d\text{ mH}$ with coupling coefficient $k = %s$. Compute their mutual inductance $M$ in millihenries (mH). Round to 2 decimal places.`, l1, l2, fmt2(k)),
			ansStr,
			fmt.Sprintf(`Applying $M = k\sqrt{L_1 L_2} = (%s)\sqrt{(%d)(%d)}$ gives $M = %s$ mH.`, fmt2(k), l1, l2, ansStr),
			physicsMeta{
				unit: "mH", dimension: "M L^2 T^-2 I^-2",
				signConvention: "mutual inductance magnitude M_12 = M_21 <= sqrt(L_1 L_2)",
				coordinates:    "pair of magnetically coupled coils",
				modelValidity:  "linear lossless magnetic coupling with 0 <= k <= 1",
				limitingCase:   "M = 0 for uncoupled coils (k = 0); M = sqrt(L_1 L_2) for perfect coupling",
			},
			map[string]string{"L1_mH": strconv.Itoa(l1), "L2_mH": strconv.Itoa(l2), "k": fmt2(k)},
		)
	case 2:
		n1 := randRange(100, 900)
		n2 := randRange(40, 800)
		v1 := randRange(24, 240)
		v2 := float64(v1*n2) / float64(n1)
		ansStr := fmt2(v2)
		return makeProblem("edyn_mut_transformer_v", kp,
			fmt.Sprintf(`An ideal AC transformer has %d primary turns and %d secondary turns. If the primary winding is driven at %d V (RMS), compute the secondary open-circuit RMS voltage $V_2$ in volts. Round to 2 decimal places.`, n1, n2, v1),
			ansStr,
			fmt.Sprintf(`Equal flux per turn gives $V_2 = V_1(N_2 / N_1) = %d(%d / %d) = %s$ V.`, v1, n2, n1, ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "RMS voltage magnitude ratio matching turns ratio",
				coordinates:    "ideal lossless two-winding AC transformer",
				modelValidity:  "ideal transformer (k = 1, negligible resistance and core loss, AC drive)",
				limitingCase:   "V_2 = V_1 for 1:1 isolation transformer; fails at DC (f = 0)",
			},
			map[string]string{"N1": strconv.Itoa(n1), "N2": strconv.Itoa(n2), "V1_V": strconv.Itoa(v1)},
		)
	default:
		n1 := randRange(80, 600)
		n2 := randRange(40, 350)
		rLoad := randRange(4, 95)
		ratio := float64(n1) / float64(n2)
		rIn := ratio * ratio * float64(rLoad)
		ansStr := fmt2(rIn)
		return makeProblem("edyn_mut_impedance", kp,
			fmt.Sprintf(`An ideal AC transformer with %d primary turns and %d secondary turns feeds a purely resistive load $R_L = %d\,\Omega$ connected across its secondary terminals. Compute the reflected input resistance $R_{\text{in}}$ seen at the primary terminals in ohms ($\Omega$). Round to 2 decimal places.`, n1, n2, rLoad),
			ansStr,
			fmt.Sprintf(`Impedance reflects quadratically with the turns ratio: $R_{\text{in}} = (N_1 / N_2)^2 R_L = (%d/%d)^2 (%d) = %s$ $\Omega$.`, n1, n2, rLoad, ansStr),
			physicsMeta{
				unit: "ohm", dimension: "M L^2 T^-3 I^-2",
				signConvention: "positive reflected resistive impedance",
				coordinates:    "ideal coupled primary-secondary transformer ports",
				modelValidity:  "ideal lossless AC transformer",
				limitingCase:   "R_in = R_L when N_1 = N_2",
			},
			map[string]string{"N1": strconv.Itoa(n1), "N2": strconv.Itoa(n2), "RL_ohm": strconv.Itoa(rLoad)},
		)
	}
}

func genDisplacementCurrent(kp int) generator.Problem {
	switch kp {
	case 1:
		dEdt := randRange(10, 250)   // in 10^12 V/(m*s)
		kappa10 := randRange(10, 85) // 1.0 to 8.5
		kappa := float64(kappa10) / 10.0
		// J_d = kappa * eps0 * (dEdt * 1e12) = kappa * 8.854 * dEdt A/m^2
		jd := kappa * constEps0 * (float64(dEdt) * 1e12)
		ansStr := fmt2(jd)
		return makeProblem("edyn_disp_jd", kp,
			fmt.Sprintf(`Inside a linear dielectric of dielectric constant $\kappa = %s$, a uniform electric field increases at rate $%d \times 10^{12}\text{ V/(m}\cdot\text{s)}$. Using $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$, compute the displacement current density $J_d = \kappa \varepsilon_0\,dE/dt$ in $\text{A/m}^2$. Round to 2 decimal places.`, fmt1(kappa), dEdt),
			ansStr,
			fmt.Sprintf(`Multiplying $\kappa \varepsilon_0 (dE/dt) = (%s)(8.854 \times 10^{-12})(%d \times 10^{12})$ gives $J_d = %s$ $\text{A/m}^2$.`, fmt1(kappa), dEdt, ansStr),
			physicsMeta{
				unit: "A/m^2", dimension: "I L^-2",
				signConvention: "J_d points in the direction of dE/dt",
				coordinates:    "uniform time-varying electric field inside dielectric",
				modelValidity:  "linear isotropic dielectric with negligible dispersion",
				limitingCase:   "J_d = 0 in static limit dE/dt = 0",
			},
			map[string]string{"kappa": fmt1(kappa), "dEdt_1e12": strconv.Itoa(dEdt)},
		)
	case 2:
		cPf := randRange(25, 450)
		dvDt := randRange(10, 180) // kV/s = 1e3 V/s
		// I_d in uA = (cPf*1e-12) * (dvDt*1e3) * 1e6 = cPf * dvDt * 1e-3
		idUa := float64(cPf*dvDt) * 1e-3
		ansStr := fmt2(idUa)
		return makeProblem("edyn_disp_cap_id", kp,
			fmt.Sprintf(`The voltage across a %d pF parallel-plate capacitor ramps steadily at %d kV/s. Compute the total displacement current $I_d$ crossing the gap between the plates in microamperes ($\mu\text{A}$). Round to 2 decimal places.`, cPf, dvDt),
			ansStr,
			fmt.Sprintf(`In a capacitor gap, $I_d = \varepsilon_0 d\Phi_E/dt = C\,dV/dt = (%d \times 10^{-12}\text{ F})(%d \times 10^3\text{ V/s}) = %s$ $\mu\text{A}$.`, cPf, dvDt, ansStr),
			physicsMeta{
				unit: "uA", dimension: "I",
				signConvention: "positive displacement current matches charging wire current",
				coordinates:    "parallel-plate capacitor gap",
				modelValidity:  "ideal capacitor with negligible fringe leakage",
				limitingCase:   "I_d equals conduction wire current I = dQ/dt identically",
			},
			map[string]string{"C_pF": strconv.Itoa(cPf), "dVdt_kVs": strconv.Itoa(dvDt)},
		)
	default:
		rPlateCm := randRange(10, 45)
		rObsCm := randRange(2, rPlateCm-1)
		curr10 := randRange(10, 120) // 1.0 to 12.0 A
		curr := float64(curr10) / 10.0
		// B in uT = mu0 * I * r / (2*pi*R^2) * 1e6 = 2e-7 * curr * (rObsCm*1e-2) / (rPlateCm*1e-2)^2 * 1e6 = 20 * curr * rObsCm / rPlateCm^2
		bUt := 20.0 * curr * float64(rObsCm) / float64(rPlateCm*rPlateCm)
		ansStr := fmt2(bUt)
		return makeProblem("edyn_disp_cap_b", kp,
			fmt.Sprintf(`A circular parallel-plate vacuum capacitor of plate radius $R = %d\text{ cm}$ charges with steady wire current %s A. Neglecting fringing and using $\mu_0/(2\pi) = 2 \times 10^{-7}\text{ T}\cdot\text{m/A}$, compute the induced magnetic field magnitude inside the gap at radius $r = %d\text{ cm}$ in $\mu\text{T}$. Round to 2 decimal places.`, rPlateCm, fmt1(curr), rObsCm),
			ansStr,
			fmt.Sprintf(`Enclosed displacement current is $I(r^2/R^2)$, so Ampere-Maxwell gives $B(r) = \mu_0 I r / (2\pi R^2) = %s$ $\mu\text{T}$.`, ansStr),
			physicsMeta{
				unit: "uT", dimension: "M T^-2 I^-1",
				signConvention: "azimuthal induced B following right-hand rule with displacement current",
				coordinates:    "cylindrical radius r < R inside circular capacitor gap",
				modelValidity:  "uniform electric field inside circular plates (negligible fringing)",
				limitingCase:   "B(0) = 0 on center axis; matches wire field at r = R",
			},
			map[string]string{"R_cm": strconv.Itoa(rPlateCm), "I_A": fmt1(curr), "r_cm": strconv.Itoa(rObsCm)},
		)
	}
}

func genMaxwellDifferential(kp int) generator.Problem {
	switch kp {
	case 1:
		by := randNonZero(-35, 35)
		cz := randNonZero(-35, 35)
		d := randRange(2, 30)
		ax := -(by + cz)
		ansStr := strconv.Itoa(ax)
		return makeProblem("edyn_maxwell_divb", kp,
			fmt.Sprintf(`A candidate magnetic field in milliteslas is $\mathbf{B}(x, y, z) = a x\,\hat{\mathbf{x}} + (%d y + %d z)\,\hat{\mathbf{y}} + (%d z)\,\hat{\mathbf{z}}$ (coordinates in meters). What value of the coefficient $a$ (in mT/m) is required by Gauss's law for magnetism $\nabla \cdot \mathbf{B} = 0$? (enter an exact number)`, by, d, cz),
			ansStr,
			fmt.Sprintf(`Taking the divergence gives $\nabla \cdot \mathbf{B} = a + (%d) + (%d) = 0$, so $a = -(%d + (%d)) = %s$ mT/m.`, by, cz, by, cz, ansStr),
			physicsMeta{
				unit: "mT/m", dimension: "M L^-1 T^-2 I^-1",
				signConvention: "exact zero divergence requires diagonal spatial derivatives to sum to zero",
				coordinates:    "3D Cartesian coordinates (x, y, z)",
				modelValidity:  "universal Maxwell divergence law (no magnetic monopoles)",
				limitingCase:   "preserved automatically for all time by Faraday's law",
			},
			map[string]string{"by": strconv.Itoa(by), "d": strconv.Itoa(d), "cz": strconv.Itoa(cz)},
		)
	case 2:
		k1 := randRange(4, 45)
		k2 := randNonZero(-30, 30)
		tVal := randRange(2, 15)
		// E = (k2 * y * t) x-hat + (k1 * x * t) y-hat  -> (curl E)_z = k1*t - k2*t -> dB_z/dt = -(k1 - k2)*t
		if k1 == k2 {
			k1 += 5
		}
		dbzDt := -(k1 - k2) * tVal
		ansStr := strconv.Itoa(dbzDt)
		return makeProblem("edyn_maxwell_faraday_curl", kp,
			fmt.Sprintf(`In a region of space, the electric field in V/m is $\mathbf{E}(x, y, t) = (%d y t)\,\hat{\mathbf{x}} + (%d x t)\,\hat{\mathbf{y}}$ (with $x, y$ in meters and $t$ in seconds). Using differential Faraday's law $\nabla \times \mathbf{E} = -\partial\mathbf{B}/\partial t$, compute $\partial B_z/\partial t$ at $t = %d\text{ s}$ in T/s. (enter an exact number)`, k2, k1, tVal),
			ansStr,
			fmt.Sprintf(`The $z$-component of curl is $(\nabla\times\mathbf{E})_z = \partial E_y/\partial x - \partial E_x/\partial y = (%d - (%d))t$. By Faraday's law, $\partial B_z/\partial t = -(%d - (%d))(%d) = %s$ T/s.`, k1, k2, k1, k2, tVal, ansStr),
			physicsMeta{
				unit: "T/s", dimension: "M T^-3 I^-1",
				signConvention: "dB/dt = -curl E in right-handed Cartesian coordinates",
				coordinates:    "2D spatial xy-plane and time t",
				modelValidity:  "exact local differential Faraday law",
				limitingCase:   "dB_z/dt = 0 at t = 0 or when curl E vanishes",
			},
			map[string]string{"k2": strconv.Itoa(k2), "k1": strconv.Itoa(k1), "t_s": strconv.Itoa(tVal)},
		)
	default:
		// Ampere-Maxwell: curl B_z = slope (mT/m), dE_z/dt = rate (10^12 V/(m*s)), solve J_z = (curlB/mu0) - eps0*dEdt in A/m^2
		slopeMt := randRange(2, 35) // mT/m -> curlB/mu0 = (slopeMt*1e-3)/(4*pi*1e-7) = slopeMt * 10000 / (4*pi) ~ 795.77 * slopeMt A/m^2
		rate12 := randRange(5, 85)  // 10^12 V/(m*s) -> eps0*dEdt = 8.854 * rate12 A/m^2
		jz := (float64(slopeMt)*1e-3)/constMu0 - constEps0*(float64(rate12)*1e12)
		ansStr := fmt2(jz)
		return makeProblem("edyn_maxwell_ampere_curl", kp,
			fmt.Sprintf(`At a point in vacuum, $(\nabla \times \mathbf{B})_z = %d\text{ mT/m}$ while the axial electric field ramps at $\partial E_z/\partial t = %d \times 10^{12}\text{ V/(m}\cdot\text{s)}$. Using $\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$ and $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$, compute the conduction current density $J_z$ from the differential Ampere-Maxwell law in $\text{A/m}^2$. Round to 2 decimal places.`, slopeMt, rate12),
			ansStr,
			fmt.Sprintf(`Solving $\nabla\times\mathbf{B} = \mu_0\mathbf{J} + \mu_0\varepsilon_0\,\partial\mathbf{E}/\partial t$ for $J_z = (\nabla\times\mathbf{B})_z/\mu_0 - \varepsilon_0\,\partial E_z/\partial t$ gives $J_z = %s$ $\text{A/m}^2$.`, ansStr),
			physicsMeta{
				unit: "A/m^2", dimension: "I L^-2",
				signConvention: "positive J_z along +z after subtracting vacuum displacement current",
				coordinates:    "local point in 3D Cartesian coordinates",
				modelValidity:  "exact differential Ampere-Maxwell law in vacuum",
				limitingCase:   "reduces to J_z = (curl B)_z / mu_0 when dE_z/dt = 0",
			},
			map[string]string{"curlBz_mTm": strconv.Itoa(slopeMt), "dEzdt_1e12": strconv.Itoa(rate12)},
		)
	}
}

func genMaxwellIntegral(kp int) generator.Problem {
	switch kp {
	case 1:
		qf1 := randRange(12, 95)
		qf2 := randNonZero(-45, 75)
		if qf1+qf2 == 0 {
			qf1 += 6
		}
		qb := randRange(-30, 30)
		phiD := qf1 + qf2
		ansStr := strconv.Itoa(phiD)
		return makeProblem("edyn_maxint_gauss_d", kp,
			fmt.Sprintf(`A closed surface inside a polarized dielectric encloses free charges $q_{f1} = %d\text{ nC}$ and $q_{f2} = %d\text{ nC}$ alongside a net bound charge $q_b = %d\text{ nC}$. Using the macroscopic integral Maxwell equation $\oint \mathbf{D}\cdot d\mathbf{A} = Q_{f,\text{enc}}$, compute the net outward electric displacement flux $\Phi_D$ in nanocoulombs (nC). (enter an exact number)`, qf1, qf2, qb),
			ansStr,
			fmt.Sprintf(`Bound charge is already absorbed into $\mathbf{D} = \varepsilon_0\mathbf{E} + \mathbf{P}$, so $\Phi_D = q_{f1} + q_{f2} = %d + (%d) = %s$ nC.`, qf1, qf2, ansStr),
			physicsMeta{
				unit: "nC", dimension: "I T",
				signConvention: "outward displacement flux equals signed enclosed free charge",
				coordinates:    "closed surface embedded in dielectric medium",
				modelValidity:  "exact macroscopic Gauss law for D in any medium",
				limitingCase:   "independent of bound charge q_b and dielectric nonlinearity",
			},
			map[string]string{"qf1_nC": strconv.Itoa(qf1), "qf2_nC": strconv.Itoa(qf2), "qb_nC": strconv.Itoa(qb)},
		)
	case 2:
		mur := randRange(5, 80)
		areaCm2 := randRange(10, 120)
		dhDt := randRange(20, 250) // kA/(m*s)
		// |oint E dot dl| = dPhi_B/dt = mu0 * mur * A * dH/dt in V
		circE := constMu0 * float64(mur) * (float64(areaCm2) * 1e-4) * (float64(dhDt) * 1e3)
		ansStr := fmt2(circE)
		return makeProblem("edyn_maxint_faraday_media", kp,
			fmt.Sprintf(`A stationary closed loop enclosing area %d $\text{cm}^2$ wraps a linear magnetic core ($\mu_r = %d$) in which the perpendicular auxiliary field $H$ ramps at %d $\text{kA/(m}\cdot\text{s)}$. Using $\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$, compute the magnitude of the electric field circulation $|\oint \mathbf{E}\cdot d\mathbf{l}|$ around the loop in volts. Round to 2 decimal places.`, areaCm2, mur, dhDt),
			ansStr,
			fmt.Sprintf(`With $B = \mu_0 \mu_r H$, Faraday's integral law gives $|\oint \mathbf{E}\cdot d\mathbf{l}| = A\mu_0\mu_r |dH/dt| = %s$ V.`, ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "magnitude of electric field loop circulation",
				coordinates:    "stationary loop bounding uniform core cross section A",
				modelValidity:  "macroscopic Faraday integral law in linear magnetic core",
				limitingCase:   "reduces to vacuum induction when mu_r = 1",
			},
			map[string]string{"A_cm2": strconv.Itoa(areaCm2), "mu_r": strconv.Itoa(mur), "dHdt_kAms": strconv.Itoa(dhDt)},
		)
	default:
		rCm := randRange(3, 25)
		jf := randRange(40, 400)     // A/m^2
		kappa10 := randRange(15, 85) // 1.5 to 8.5
		kappa := float64(kappa10) / 10.0
		dEdt := randRange(2, 35) // 10^12 V/(m*s)
		rM := float64(rCm) / 100.0
		area := math.Pi * rM * rM
		iFree := float64(jf) * area
		iDisp := kappa * constEps0 * (float64(dEdt) * 1e12) * area
		hVal := (iFree + iDisp) / (2.0 * math.Pi * rM)
		ansStr := fmt2(hVal)
		return makeProblem("edyn_maxint_ampere_h", kp,
			fmt.Sprintf(`A circular Amperian loop of radius %d cm lies in a uniform linear dielectric ($\kappa = %s$) carrying uniform perpendicular free current density $J_f = %d\text{ A/m}^2$ and a parallel electric field ramping at $%d \times 10^{12}\text{ V/(m}\cdot\text{s)}$. Using $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$, compute the azimuthal auxiliary field $H$ on the loop in A/m. Round to 2 decimal places.`, rCm, fmt1(kappa), jf, dEdt),
			ansStr,
			fmt.Sprintf(`Total enclosed current density is $J_f + \kappa\varepsilon_0\,dE/dt$. Dividing total enclosed flux $\pi r^2(J_f + \kappa\varepsilon_0\,dE/dt)$ by circumference $2\pi r$ gives $H = \frac{r}{2}(J_f + \kappa\varepsilon_0\,dE/dt) = %s$ A/m.`, ansStr),
			physicsMeta{
				unit: "A/m", dimension: "I L^-1",
				signConvention: "azimuthal H follows right-hand rule with total free plus displacement current",
				coordinates:    "circular Amperian loop of radius r in uniform medium",
				modelValidity:  "macroscopic Ampere-Maxwell integral law in linear dielectric",
				limitingCase:   "reduces to magnetostatic H = J_f r / 2 when dE/dt = 0",
			},
			map[string]string{"r_cm": strconv.Itoa(rCm), "kappa": fmt1(kappa), "Jf_Am2": strconv.Itoa(jf), "dEdt_1e12": strconv.Itoa(dEdt)},
		)
	}
}

func genPoyntingTheorem(kp int) generator.Problem {
	switch kp {
	case 1:
		eVm := randRange(40, 850)
		bUt := randRange(2, 65) // uT = 1e-6 T
		// S = E * B / mu0 in W/m^2
		sWm2 := float64(eVm) * (float64(bUt) * 1e-6) / constMu0
		ansStr := fmt2(sWm2)
		return makeProblem("edyn_poynting_flux", kp,
			fmt.Sprintf(`At an instant in vacuum, perpendicular electric and magnetic fields have magnitudes $E = %d\text{ V/m}$ and $B = %d\,\mu\text{T}$. Using $\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$, compute the instantaneous Poynting energy flux magnitude $S$ in $\text{W/m}^2$. Round to 2 decimal places.`, eVm, bUt),
			ansStr,
			fmt.Sprintf(`For orthogonal fields, $S = E B / \mu_0 = (%d\text{ V/m})(%d \times 10^{-6}\text{ T}) / (4\pi \times 10^{-7}) = %s$ $\text{W/m}^2$.`, eVm, bUt, ansStr),
			physicsMeta{
				unit: "W/m^2", dimension: "M T^-3",
				signConvention: "energy flow direction follows right-hand rule E x B",
				coordinates:    "orthogonal E and B vectors at a point in vacuum",
				modelValidity:  "instantaneous vacuum Poynting vector S = (E x B)/mu_0",
				limitingCase:   "S = 0 when E and B are parallel",
			},
			map[string]string{"E_Vm": strconv.Itoa(eVm), "B_uT": strconv.Itoa(bUt)},
		)
	case 2:
		e0 := randRange(80, 950)
		areaMm2 := randRange(2, 55)
		// I = E0^2 / (2 * 377), P in mW = I * (areaMm2 * 1e-6) * 1e3 = I * areaMm2 * 1e-3
		pMw := (float64(e0*e0) / (2.0 * constZ0)) * (float64(areaMm2) * 1e-3)
		ansStr := fmt2(pMw)
		return makeProblem("edyn_poynting_laser", kp,
			fmt.Sprintf(`A monochromatic laser beam in vacuum has peak electric field amplitude $E_0 = %d\text{ V/m}$ uniformly across a beam cross section of area %d $\text{mm}^2$. Using vacuum wave impedance $Z_0 = 377\,\Omega$, compute the time-averaged beam power in milliwatts (mW). Round to 2 decimal places.`, e0, areaMm2),
			ansStr,
			fmt.Sprintf(`Average irradiance is $I = E_0^2 / (2 Z_0) = %d^2 / 754$ $\text{W/m}^2$. Multiplying by area %d $\times 10^{-6}$ $\text{m}^2$ gives $P = %s$ mW.`, e0, areaMm2, ansStr),
			physicsMeta{
				unit: "mW", dimension: "M L^2 T^-3",
				signConvention: "positive average power flowing along beam propagation axis",
				coordinates:    "beam cross section perpendicular to propagation wavevector",
				modelValidity:  "plane monochromatic wave in vacuum (Z_0 = mu_0 c approx 377 ohm)",
				limitingCase:   "power scales quadratically with field amplitude E_0^2",
			},
			map[string]string{"E0_Vm": strconv.Itoa(e0), "A_mm2": strconv.Itoa(areaMm2)},
		)
	default:
		curr10 := randRange(15, 95) // 1.5 to 9.5 A
		curr := float64(curr10) / 10.0
		volt := randRange(10, 120)
		aMm := randRange(1, 12)
		lenCm := randRange(10, 85)
		// S_in = V * I / (2 * pi * a * L) in kW/m^2
		aM := float64(aMm) * 1e-3
		lM := float64(lenCm) * 1e-2
		sInKw := (float64(volt) * curr / (2.0 * math.Pi * aM * lM)) / 1000.0
		ansStr := fmt2(sInKw)
		return makeProblem("edyn_poynting_resistor", kp,
			fmt.Sprintf(`A uniform cylindrical resistor of radius %d mm and length %d cm carries steady current %s A under a potential drop of %d V. Compute the magnitude of the radially inward Poynting flux $S$ at the cylindrical outer surface in $\text{kW/m}^2$. Round to 2 decimal places.`, aMm, lenCm, fmt1(curr), volt),
			ansStr,
			fmt.Sprintf(`By Poynting's theorem, total Joule power $P = V I = %s$ W enters radially through lateral area $2\pi a L$, giving $S = V I / (2\pi a L) = %s$ $\text{kW/m}^2$.`, fmt2(float64(volt)*curr), ansStr),
			physicsMeta{
				unit: "kW/m^2", dimension: "M T^-3",
				signConvention: "radially inward Poynting flux into the ohmic wire",
				coordinates:    "outer cylindrical surface at radius a along resistor of length L",
				modelValidity:  "steady DC ohmic cylinder with uniform axial E and azimuthal B",
				limitingCase:   "integrating S over 2 pi a L recovers Joule heating V I exactly",
			},
			map[string]string{"a_mm": strconv.Itoa(aMm), "L_cm": strconv.Itoa(lenCm), "I_A": fmt1(curr), "V_V": strconv.Itoa(volt)},
		)
	}
}

func genEmMomentum(kp int) generator.Problem {
	switch kp {
	case 1:
		eKvm := randRange(15, 220) // kV/m
		bMt := randRange(5, 120)   // mT
		// g = eps0 * E * B in nN*s/m^3 = 8.854e-12 * (eKvm*1e3) * (bMt*1e-3) * 1e9 = 8.854e-3 * eKvm * bMt
		gNano := constEps0 * (float64(eKvm) * 1e3) * (float64(bMt) * 1e-3) * 1e9
		ansStr := fmt2(gNano)
		return makeProblem("edyn_mom_density", kp,
			fmt.Sprintf(`In a vacuum region, orthogonal electric and magnetic fields have magnitudes $E = %d\text{ kV/m}$ and $B = %d\text{ mT}$. Using $\varepsilon_0 = 8.854 \times 10^{-12}\text{ F/m}$, compute the electromagnetic linear momentum density magnitude $g = \varepsilon_0 E B$ in $\text{nN}\cdot\text{s/m}^3$. Round to 2 decimal places.`, eKvm, bMt),
			ansStr,
			fmt.Sprintf(`Momentum density is $g = \varepsilon_0 E B = (8.854 \times 10^{-12})(%d \times 10^3)(%d \times 10^{-3}) = %s$ $\text{nN}\cdot\text{s/m}^3$.`, eKvm, bMt, ansStr),
			physicsMeta{
				unit: "nN s/m^3", dimension: "M L^-2 T^-1",
				signConvention: "momentum density g points along E x B",
				coordinates:    "orthogonal E and B vectors in vacuum",
				modelValidity:  "exact vacuum electromagnetic momentum density g = S / c^2",
				limitingCase:   "g vanishes when E and B are parallel",
			},
			map[string]string{"E_kVm": strconv.Itoa(eKvm), "B_mT": strconv.Itoa(bMt)},
		)
	case 2:
		iWm2 := randRange(200, 3600)
		areaM2 := randRange(20, 650)
		rPct := randRange(10, 100) // reflectance R = rPct/100
		refl := float64(rPct) / 100.0
		// F in mN = (1 + R) * I * A / c * 1e3
		fMn := (1.0 + refl) * float64(iWm2*areaM2) / constC * 1e3
		ansStr := fmt2(fMn)
		return makeProblem("edyn_mom_rad_pressure", kp,
			fmt.Sprintf(`A collimated light beam of average intensity %d $\text{W/m}^2$ strikes a flat solar sail of area %d $\text{m}^2$ and normal reflectance $R = %s$ at normal incidence. Using $c = 3 \times 10^8\text{ m/s}$, compute the total radiation thrust force on the sail in millinewtons (mN). Round to 2 decimal places.`, iWm2, areaM2, fmt2(refl)),
			ansStr,
			fmt.Sprintf(`Radiation pressure for reflectance $R$ is $P_{\text{rad}} = (1 + R) I / c$, giving thrust $F = (1 + %s)(%d)(%d) / (3 \times 10^8) = %s$ mN.`, fmt2(refl), iWm2, areaM2, ansStr),
			physicsMeta{
				unit: "mN", dimension: "M L T^-2",
				signConvention: "thrust force directed along incident beam propagation direction",
				coordinates:    "normal incidence onto flat sail of area A",
				modelValidity:  "collimated plane wave in vacuum with partial reflectance R in [0, 1]",
				limitingCase:   "F = I A/c for perfect absorber (R = 0); F = 2 I A/c for perfect mirror (R = 1)",
			},
			map[string]string{"I_Wm2": strconv.Itoa(iWm2), "A_m2": strconv.Itoa(areaM2), "R": fmt2(refl)},
		)
	default:
		b10 := randRange(10, 150) // 1.0 to 15.0 T
		bT := float64(b10) / 10.0
		areaCm2 := randRange(10, 95)
		// Magnetic pressure P_B = B^2 / (2 mu0), force in kN = P_B * (areaCm2 * 1e-4) / 1000
		fKn := (bT * bT / (2.0 * constMu0)) * (float64(areaCm2) * 1e-4) / 1000.0
		ansStr := fmt2(fKn)
		return makeProblem("edyn_mom_stress_tensor", kp,
			fmt.Sprintf(`A strong uniform magnetic field of magnitude %s T runs parallel to the flat inner wall of a superconducting magnet coil of area %d $\text{cm}^2$ (with negligible field outside the wall). Using the Maxwell stress tensor magnetic pressure $P_B = B^2 / (2\mu_0)$ and $\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$, compute the outward magnetic force on that wall patch in kilonewtons (kN). Round to 2 decimal places.`, fmt1(bT), areaCm2),
			ansStr,
			fmt.Sprintf(`Magnetic pressure is $P_B = (%s\text{ T})^2 / (2\mu_0)$, so multiplying by area %d $\times 10^{-4}$ $\text{m}^2$ yields outward force $F = %s$ kN.`, fmt1(bT), areaCm2, ansStr),
			physicsMeta{
				unit: "kN", dimension: "M L T^-2",
				signConvention: "outward normal pressure pushing perpendicular to magnetic field lines",
				coordinates:    "flat wall parallel to uniform field B",
				modelValidity:  "Maxwell stress tensor in vacuum with negligible external field",
				limitingCase:   "pressure scales quadratically as B^2",
			},
			map[string]string{"B_T": fmt1(bT), "A_cm2": strconv.Itoa(areaCm2)},
		)
	}
}

func genGaugePotentials(kp int) generator.Problem {
	switch kp {
	case 1:
		a := randNonZero(-35, 35)
		b := randNonZero(-35, 35)
		c := randNonZero(-35, 35)
		d := randNonZero(-35, 35)
		// V = a*x + b*t, A_x = c*x + d*t -> E_x = -dV/dx - dA_x/dt = -a - d
		if a+d == 0 {
			a += 5
		}
		ex := -(a + d)
		ansStr := strconv.Itoa(ex)
		return makeProblem("edyn_gauge_efield", kp,
			fmt.Sprintf(`Electrodynamic potentials in one dimension are $V(x, t) = (%d) x + (%d) t$ (volts) and $\mathbf{A}(x, t) = \bigl((%d) x + (%d) t\bigr)\,\hat{\mathbf{x}}\text{ V}\cdot\text{s/m}$ (with $x$ in meters and $t$ in seconds). Compute the physical electric field component $E_x$ in V/m. (enter an exact number)`, a, b, c, d),
			ansStr,
			fmt.Sprintf(`Using $\mathbf{E} = -\nabla V - \partial\mathbf{A}/\partial t$ gives $E_x = -(%d) - (%d) = %s$ V/m.`, a, d, ansStr),
			physicsMeta{
				unit: "V/m", dimension: "M L T^-3 I^-1",
				signConvention: "E = -grad V - dA/dt",
				coordinates:    "1D space-time (x, t) in SI units",
				modelValidity:  "exact electrodynamic potential representation",
				limitingCase:   "reduces to E = -grad V when A is static (d = 0)",
			},
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d)},
		)
	case 2:
		vCoeff := randRange(10, 95)
		lamCoeff := randNonZero(-40, 40)
		x0 := randRange(1, 12)
		// V = vCoeff * x, Lambda = lamCoeff * x * t -> V' = V - dLambda/dt = (vCoeff - lamCoeff) * x, evaluated at x0
		if vCoeff == lamCoeff {
			vCoeff += 7
		}
		vPrime := (vCoeff - lamCoeff) * x0
		ansStr := strconv.Itoa(vPrime)
		return makeProblem("edyn_gauge_transform", kp,
			fmt.Sprintf(`Starting from scalar potential $V(x, t) = %d x$ (volts, $x$ in meters), apply a gauge transformation with gauge function $\Lambda(x, t) = (%d) x t$ ($\text{V}\cdot\text{s}$). Compute the transformed scalar potential $V'(x, t)$ at $x = %d\text{ m}$ in volts. (enter an exact number)`, vCoeff, lamCoeff, x0),
			ansStr,
			fmt.Sprintf(`Under a gauge transformation, $V' = V - \partial\Lambda/\partial t = %d x - (%d) x = %d x$. At $x = %d$ m, $V' = %s$ V.`, vCoeff, lamCoeff, vCoeff-lamCoeff, x0, ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "V' = V - dLambda/dt paired with A' = A + grad Lambda",
				coordinates:    "1D coordinate x and time t",
				modelValidity:  "exact U(1) electromagnetic gauge invariance",
				limitingCase:   "physical E and B fields remain strictly unchanged for any smooth Lambda",
			},
			map[string]string{"vCoeff": strconv.Itoa(vCoeff), "lamCoeff": strconv.Itoa(lamCoeff), "x0": strconv.Itoa(x0)},
		)
	default:
		// Lorenz gauge: div A + (1/c^2) dV/dt = 0 -> given dV/dt in 10^12 V/s and c = 3e8 m/s (c^2 = 9e16), div A in uT = -(dV/dt / c^2) * 1e6 = -(rate12 * 1e12 / 9e16) * 1e6 = -rate12 * 100 / 9
		rate12 := randRange(12, 240)
		// Also include a y-component of A: A = (alpha x) x-hat + (beta y) y-hat (in uT*m = uV*s/m). Given beta (in uT), find alpha so alpha + beta + (1/c^2) dV/dt = 0!
		betaUt := randRange(-60, 60)
		alphaUt := -float64(betaUt) - (float64(rate12)*1e12)/(constC*constC)*1e6
		ansStr := fmt2(alphaUt)
		return makeProblem("edyn_gauge_lorenz", kp,
			fmt.Sprintf(`In a region where $\partial V/\partial t = %d \times 10^{12}\text{ V/s}$ ($c = 3 \times 10^8\text{ m/s}$), a vector potential has the form $\mathbf{A}(x, y) = (\alpha x\,\hat{\mathbf{x}} + (%d) y\,\hat{\mathbf{y}})\,\mu\text{V}\cdot\text{s/m}$ ($x, y$ in meters). Find the coefficient $\alpha$ (in $\mu\text{T}$) required to satisfy the Lorenz gauge condition $\nabla\cdot\mathbf{A} + c^{-2}\partial V/\partial t = 0$. Round to 2 decimal places.`, rate12, betaUt),
			ansStr,
			fmt.Sprintf(`Converting $c^{-2}\partial V/\partial t = (%d \times 10^{12}) / (9 \times 10^{16}) = %s$ $\mu\text{T}$ and solving $\alpha + (%d) + %s = 0$ gives $\alpha = %s$ $\mu\text{T}$.`, rate12, fmt2((float64(rate12)*1e12)/(constC*constC)*1e6), betaUt, fmt2((float64(rate12)*1e12)/(constC*constC)*1e6), ansStr),
			physicsMeta{
				unit: "uT", dimension: "M T^-2 I^-1",
				signConvention: "Lorenz gauge div A + (1/c^2) dV/dt = 0",
				coordinates:    "2D Cartesian (x, y) and time t",
				modelValidity:  "relativistically covariant Lorenz gauge in vacuum",
				limitingCase:   "reduces to Coulomb gauge alpha + beta = 0 when dV/dt = 0",
			},
			map[string]string{"dVdt_1e12": strconv.Itoa(rate12), "beta_uT": strconv.Itoa(betaUt)},
		)
	}
}
