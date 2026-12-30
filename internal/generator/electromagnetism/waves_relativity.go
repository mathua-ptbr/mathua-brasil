package electromagnetism

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func wavesRelativityConcepts() []emGen {
	return []emGen{
		{id: "em.wave.wave_equation", label: "Electromagnetic wave equation in vacuum", gen: genWaveEquation},
		{id: "em.wave.plane_polarization", label: "Plane electromagnetic waves and polarization", gen: genPlanePolarization},
		{id: "em.wave.fresnel_reflection", label: "Reflection, refraction and Fresnel equations", gen: genFresnelReflection},
		{id: "em.wave.conductors_skin", label: "Electromagnetic waves in conductors and skin depth", gen: genConductorsSkin},
		{id: "em.wave.waveguides", label: "Rectangular waveguides and cutoff frequencies", gen: genWaveguides},
		{id: "em.wave.resonant_cavities", label: "Electromagnetic resonant cavities and quality factor", gen: genResonantCavities},
		{id: "em.wave.retarded_potentials", label: "Retarded potentials and causal propagation", gen: genRetardedPotentials},
		{id: "em.wave.dipole_radiation", label: "Electric dipole radiation and Larmor formula", gen: genDipoleRadiation},
		{id: "em.wave.field_tensor", label: "Relativistic electromagnetic field tensor", gen: genFieldTensor},
		{id: "em.wave.covariant_maxwell", label: "Covariant Maxwell equations and field invariants", gen: genCovariantMaxwell},
	}
}

func genWaveEquation(kp int) generator.Problem {
	switch kp {
	case 1:
		f10 := randRange(150, 9950) // 15.0 to 995.0 MHz -> 9,801 distinct values!
		freq := float64(f10) / 10.0
		lamCm := (constC / (freq * 1e6)) * 100.0
		ansStr := fmt2(lamCm)
		return makeProblem("wave_eq_lambda", kp,
			fmt.Sprintf(`An electromagnetic wave propagates in vacuum at frequency %s MHz. Using $c = 3 \times 10^8\text{ m/s}$, compute its vacuum wavelength $\lambda$ in centimeters (cm). Round to 2 decimal places.`, fmt1(freq)),
			ansStr,
			fmt.Sprintf(`From $c = \lambda f$, the wavelength is $\lambda = (3 \times 10^8\text{ m/s}) / (%s \times 10^6\text{ Hz}) = %s$ cm.`, fmt1(freq), ansStr),
			physicsMeta{
				unit: "cm", dimension: "L",
				signConvention: "positive spatial wavelength",
				coordinates:    "1D propagation in homogeneous vacuum",
				modelValidity:  "nondispersive vacuum electromagnetic wave equation",
				limitingCase:   "lambda scales inversely with frequency f",
			},
			map[string]string{"f_MHz": fmt1(freq)},
		)
	case 2:
		lam0Nm := randRange(380, 950)
		kappa100 := randRange(144, 625) // kappa = 1.44 to 6.25 -> n = 1.2 to 2.5
		kappa := float64(kappa100) / 100.0
		nIdx := math.Sqrt(kappa)
		lamMed := float64(lam0Nm) / nIdx
		ansStr := fmt2(lamMed)
		return makeProblem("wave_eq_medium_lambda", kp,
			fmt.Sprintf(`Monochromatic light with vacuum wavelength %d nm enters a non-magnetic ($\mu_r = 1$) lossless dielectric whose optical relative permittivity is $\kappa = %s$. Compute the wavelength of the light inside the dielectric in nanometers (nm). Round to 2 decimal places.`, lam0Nm, fmt2(kappa)),
			ansStr,
			fmt.Sprintf(`Refractive index is $n = \sqrt{\kappa} = \sqrt{%s} = %s$. At fixed frequency, $\lambda_{\text{med}} = \lambda_0 / n = %d / %s = %s$ nm.`, fmt2(kappa), fmt2(nIdx), lam0Nm, fmt2(nIdx), ansStr),
			physicsMeta{
				unit: "nm", dimension: "L",
				signConvention: "positive compressed wavelength in medium",
				coordinates:    "propagation across vacuum-dielectric interface",
				modelValidity:  "linear non-magnetic transparent dielectric at optical frequency",
				limitingCase:   "lambda_med -> lambda_0 in vacuum (kappa = 1)",
			},
			map[string]string{"lambda0_nm": strconv.Itoa(lam0Nm), "kappa": fmt2(kappa)},
		)
	default:
		e010 := randRange(15, 950) // 1.5 to 95.0 V/m
		e0 := float64(e010) / 10.0
		n100 := randRange(100, 260) // 1.00 to 2.60
		nIdx := float64(n100) / 100.0
		// B0 in nT = (n * E0 / c) * 1e9
		b0Nt := (nIdx * e0 / constC) * 1e9
		ansStr := fmt2(b0Nt)
		return makeProblem("wave_eq_eb_ratio", kp,
			fmt.Sprintf(`A plane electromagnetic wave travels through a transparent non-magnetic medium of refractive index $n = %s$ with peak electric field amplitude $E_0 = %s\text{ V/m}$. Using $c = 3 \times 10^8\text{ m/s}$, compute the peak magnetic field amplitude $B_0$ in nanoteslas (nT). Round to 2 decimal places.`, fmt2(nIdx), fmt1(e0)),
			ansStr,
			fmt.Sprintf(`In a dielectric of wave speed $v = c/n$, $B_0 = E_0 / v = n E_0 / c = (%s)(%s) / (3 \times 10^8) = %s$ nT.`, fmt2(nIdx), fmt1(e0), ansStr),
			physicsMeta{
				unit: "nT", dimension: "M T^-2 I^-1",
				signConvention: "B_0 = n E_0 / c in phase with E_0 and perpendicular to k and E",
				coordinates:    "transverse plane wave triad (E, B, k-hat)",
				modelValidity:  "lossless non-magnetic linear dielectric",
				limitingCase:   "reduces to B_0 = E_0 / c in vacuum (n = 1)",
			},
			map[string]string{"n": fmt2(nIdx), "E0_Vm": fmt1(e0)},
		)
	}
}

func genPlanePolarization(kp int) generator.Problem {
	switch kp {
	case 1:
		k10 := randRange(15, 250) // 1.5 to 25.0 rad/m
		kVal := float64(k10) / 10.0
		w10 := randRange(20, 650) // omega in 10^8 rad/s -> 2.0 to 65.0 x 10^8 rad/s
		wVal := float64(w10) / 10.0
		// v_p in 10^8 m/s = wVal / kVal
		vp8 := wVal / kVal
		ansStr := fmt2(vp8)
		return makeProblem("wave_pol_phase_speed", kp,
			fmt.Sprintf(`A monochromatic plane wave in a dielectric has phase $\phi(z, t) = %s z - (%s \times 10^8) t$ (with $z$ in meters and $t$ in seconds). Compute its phase velocity $v_p$ in units of $10^8\text{ m/s}$. Round to 2 decimal places.`, fmt1(kVal), fmt1(wVal)),
			ansStr,
			fmt.Sprintf(`With wavenumber $k = %s$ rad/m and angular frequency $\omega = %s \times 10^8$ rad/s, phase velocity is $v_p = \omega / k = %s \times 10^8$ m/s.`, fmt1(kVal), fmt1(wVal), ansStr),
			physicsMeta{
				unit: "10^8 m/s", dimension: "L T^-1",
				signConvention: "phase kz - omega t propagates in +z direction",
				coordinates:    "1D propagation coordinate z and time t",
				modelValidity:  "monochromatic plane wave in linear isotropic medium",
				limitingCase:   "v_p = c when omega/k = 3 x 10^8 m/s",
			},
			map[string]string{"k_radm": fmt1(kVal), "omega_1e8": fmt1(wVal)},
		)
	case 2:
		i0 := randRange(20, 280)
		th1 := randRange(12, 75)
		th2 := randRange(12, 75)
		// Unpolarized light -> polarizer 1 (1/2) -> polarizer 2 at relative angle th1 -> polarizer 3 at relative angle th2
		iOut := 0.5 * float64(i0) * math.Pow(math.Cos(deg2rad(float64(th1))), 2) * math.Pow(math.Cos(deg2rad(float64(th2))), 2)
		ansStr := fmt2(iOut)
		return makeProblem("wave_pol_malus", kp,
			fmt.Sprintf(`Unpolarized light of intensity %d $\text{W/m}^2$ passes sequentially through three ideal linear polarizers. The second polarizer's axis is rotated %d degrees from the first, and the third polarizer's axis is rotated an additional %d degrees from the second. Compute the final transmitted intensity in $\text{W/m}^2$. Round to 2 decimal places.`, i0, th1, th2),
			ansStr,
			fmt.Sprintf(`The first polarizer halves unpolarized light to %s $\text{W/m}^2$. Applying Malus's law twice gives $I = \frac{1}{2}(%d)\cos^2(%d^\circ)\cos^2(%d^\circ) = %s$ $\text{W/m}^2$.`, fmt2(0.5*float64(i0)), i0, th1, th2, ansStr),
			physicsMeta{
				unit: "W/m^2", dimension: "M T^-3",
				signConvention: "nonnegative transmitted optical irradiance",
				coordinates:    "relative polarizer transmission angles in transverse plane",
				modelValidity:  "ideal lossless linear polarizers in sequence",
				limitingCase:   "I = 0 if any adjacent pair is crossed at 90 degrees",
			},
			map[string]string{"I0_Wm2": strconv.Itoa(i0), "theta1_deg": strconv.Itoa(th1), "theta2_deg": strconv.Itoa(th2)},
		)
	default:
		ex := randRange(15, 220)
		ey := randRange(15, 220)
		// Superposed orthogonal modes with phase shift 90 deg (elliptical/circular): total time-averaged intensity I = (Ex^2 + Ey^2) / (2 * Z0)
		iTot := float64(ex*ex+ey*ey) / (2.0 * constZ0)
		ansStr := fmt2(iTot)
		return makeProblem("wave_pol_elliptical_intensity", kp,
			fmt.Sprintf(`An elliptically polarized plane wave in vacuum has orthogonal electric field amplitudes $E_{0x} = %d\text{ V/m}$ and $E_{0y} = %d\text{ V/m}$ with a relative phase shift of $\pi/2\text{ rad}$. Using $Z_0 = 377\,\Omega$, compute the total time-averaged wave intensity in $\text{W/m}^2$. Round to 2 decimal places.`, ex, ey),
			ansStr,
			fmt.Sprintf(`Orthogonal polarization components do not interfere in time-averaged intensity: $I = (E_{0x}^2 + E_{0y}^2) / (2 Z_0) = (%d^2 + %d^2)/754 = %s$ $\text{W/m}^2$.`, ex, ey, ansStr),
			physicsMeta{
				unit: "W/m^2", dimension: "M T^-3",
				signConvention: "total irradiance sums intensities of orthogonal transverse modes",
				coordinates:    "transverse xy polarization basis for wave along +z",
				modelValidity:  "monochromatic plane wave in vacuum",
				limitingCase:   "reduces to circular polarization I = E_0^2 / Z_0 when E_0x = E_0y",
			},
			map[string]string{"Ex_Vm": strconv.Itoa(ex), "Ey_Vm": strconv.Itoa(ey)},
		)
	}
}

func genFresnelReflection(kp int) generator.Problem {
	switch kp {
	case 1:
		n2100 := randRange(100, 150)      // 1.00 to 1.50
		n1100 := randRange(n2100+20, 260) // strictly denser n1 > n2
		n1 := float64(n1100) / 100.0
		n2 := float64(n2100) / 100.0
		thC := math.Asin(n2/n1) * 180.0 / math.Pi
		ansStr := fmt2(thC)
		return makeProblem("wave_fresnel_critical", kp,
			fmt.Sprintf(`Light travels inside an optical core of refractive index $n_1 = %s$ toward a smooth boundary with cladding of refractive index $n_2 = %s$. Compute the critical angle $\theta_c$ for total internal reflection in degrees. Round to 2 decimal places.`, fmt2(n1), fmt2(n2)),
			ansStr,
			fmt.Sprintf(`Setting $\theta_t = 90^\circ$ in Snell's law gives $\sin\theta_c = n_2 / n_1 = %s / %s$, so $\theta_c = \arcsin(%s) = %s$ degrees.`, fmt2(n2), fmt2(n1), fmt2(n2/n1), ansStr),
			physicsMeta{
				unit: "deg", dimension: "1",
				signConvention: "critical angle measured from interface normal in (0, 90) degrees",
				coordinates:    "plane of incidence normal to dielectric interface",
				modelValidity:  "lossless dielectrics with n_1 > n_2",
				limitingCase:   "theta_c -> 90 degrees as n_2 -> n_1; TIR does not occur if n_1 <= n_2",
			},
			map[string]string{"n1": fmt2(n1), "n2": fmt2(n2)},
		)
	case 2:
		n1100 := randRange(100, 160)
		n2100 := randRange(n1100+15, 280)
		n1 := float64(n1100) / 100.0
		n2 := float64(n2100) / 100.0
		rPow := math.Pow((n1-n2)/(n1+n2), 2) * 100.0 // percentage reflectance
		ansStr := fmt2(rPow)
		return makeProblem("wave_fresnel_normal_r", kp,
			fmt.Sprintf(`A light beam strikes a smooth flat boundary from medium 1 ($n_1 = %s$) into medium 2 ($n_2 = %s$) at normal incidence (both media non-magnetic). Compute the normal-incidence power reflectance $R$ expressed as a percentage (0 to 100). Round to 2 decimal places.`, fmt2(n1), fmt2(n2)),
			ansStr,
			fmt.Sprintf(`Normal-incidence Fresnel reflectance is $R = ((n_1 - n_2)/(n_1 + n_2))^2 = ((%s - %s)/(%s + %s))^2 = %s$ percent.`, fmt2(n1), fmt2(n2), fmt2(n1), fmt2(n2), ansStr),
			physicsMeta{
				unit: "%", dimension: "1",
				signConvention: "power reflectance fraction in [0, 100] percent",
				coordinates:    "normal incidence (theta_i = 0) at flat dielectric boundary",
				modelValidity:  "lossless non-magnetic linear dielectrics (R + T = 1)",
				limitingCase:   "R = 0 when n_1 = n_2; R -> 100% as n_2/n_1 -> infinity",
			},
			map[string]string{"n1": fmt2(n1), "n2": fmt2(n2)},
		)
	default:
		n1100 := randRange(100, 165)
		n2100 := randRange(120, 275)
		if n2100 == n1100 {
			n2100 += 18
		}
		n1 := float64(n1100) / 100.0
		n2 := float64(n2100) / 100.0
		thB := math.Atan(n2/n1) * 180.0 / math.Pi
		ansStr := fmt2(thB)
		return makeProblem("wave_fresnel_brewster", kp,
			fmt.Sprintf(`A $p$-polarized electromagnetic wave propagates from medium 1 ($n_1 = %s$) toward a flat interface with medium 2 ($n_2 = %s$), both non-magnetic. Compute Brewster's polarizing angle $\theta_B$ at which reflected power vanishes, in degrees. Round to 2 decimal places.`, fmt2(n1), fmt2(n2)),
			ansStr,
			fmt.Sprintf(`Brewster's condition $\tan\theta_B = n_2 / n_1 = %s / %s$ yields $\theta_B = \arctan(%s) = %s$ degrees.`, fmt2(n2), fmt2(n1), fmt2(n2/n1), ansStr),
			physicsMeta{
				unit: "deg", dimension: "1",
				signConvention: "polarizing angle measured from interface normal",
				coordinates:    "plane of incidence for p-polarized wave",
				modelValidity:  "non-magnetic lossless dielectrics (mu_r1 = mu_r2 = 1)",
				limitingCase:   "theta_B = 45 degrees as n_2 -> n_1; theta_B + theta_t = 90 degrees",
			},
			map[string]string{"n1": fmt2(n1), "n2": fmt2(n2)},
		)
	}
}

func genConductorsSkin(kp int) generator.Problem {
	switch kp {
	case 1:
		fKhz := randRange(2, 250)
		sigMs := randRange(4, 65) // MS/m = 1e6 S/m
		deltaMm := (1.0 / math.Sqrt(math.Pi*(float64(fKhz)*1e3)*constMu0*(float64(sigMs)*1e6))) * 1000.0
		ansStr := fmt2(deltaMm)
		return makeProblem("wave_skin_depth", kp,
			fmt.Sprintf(`A non-magnetic metal conductor ($\mu_r = 1$) of conductivity $\sigma = %d\text{ MS/m}$ carries a sinusoidal electromagnetic wave at frequency %d kHz. Using $\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$, compute the good-conductor skin depth $\delta$ in millimeters (mm). Round to 2 decimal places.`, sigMs, fKhz),
			ansStr,
			fmt.Sprintf(`The good-conductor skin depth is $\delta = 1/\sqrt{\pi f \mu_0 \sigma} = 1/\sqrt{\pi(%d \times 10^3)(4\pi \times 10^{-7})(%d \times 10^6)} = %s$ mm.`, fKhz, sigMs, ansStr),
			physicsMeta{
				unit: "mm", dimension: "L",
				signConvention: "positive 1/e field penetration depth",
				coordinates:    "depth z normal to flat conducting surface",
				modelValidity:  "good-conductor limit sigma >> omega epsilon",
				limitingCase:   "delta -> 0 as f -> infinity or sigma -> infinity (perfect conductor)",
			},
			map[string]string{"sigma_MSm": strconv.Itoa(sigMs), "f_kHz": strconv.Itoa(fKhz)},
		)
	case 2:
		delta10 := randRange(10, 85) // 1.0 to 8.5 mm
		delta := float64(delta10) / 10.0
		z10 := randRange(5, 120) // 0.5 to 12.0 mm
		zMm := float64(z10) / 10.0
		// Intensity percentage surviving = 100 * exp(-2 z / delta)
		pct := 100.0 * math.Exp(-2.0*zMm/delta)
		ansStr := fmt2(pct)
		return makeProblem("wave_skin_atten", kp,
			fmt.Sprintf(`An electromagnetic wave enters a flat metal shield whose skin depth at the operating frequency is $\delta = %s\text{ mm}$. Compute the percentage (0 to 100) of incident wave intensity surviving at depth $z = %s\text{ mm}$. Round to 2 decimal places.`, fmt1(delta), fmt1(zMm)),
			ansStr,
			fmt.Sprintf(`Because intensity scales as $E^2$, $I(z)/I_0 = e^{-2z/\delta} = e^{-2(%s)/(%s)}$, giving %s percent surviving.`, fmt1(zMm), fmt1(delta), ansStr),
			physicsMeta{
				unit: "%", dimension: "1",
				signConvention: "attenuated intensity fraction in (0, 100] percent",
				coordinates:    "penetration depth z >= 0 inside flat conductor",
				modelValidity:  "exponential attenuation inside thick good conductor",
				limitingCase:   "100% at z = 0; 13.53% at z = delta",
			},
			map[string]string{"delta_mm": fmt1(delta), "z_mm": fmt1(zMm)},
		)
	default:
		fKhz := randRange(5, 250)
		delta10 := randRange(10, 120) // 1.0 to 12.0 mm
		delta := float64(delta10) / 10.0
		// v_p = omega * delta = 2 * pi * (fKhz*1e3) * (delta*1e-3) = 2 * pi * fKhz * delta m/s
		vp := 2.0 * math.Pi * float64(fKhz) * delta
		ansStr := fmt2(vp)
		return makeProblem("wave_skin_vp", kp,
			fmt.Sprintf(`Inside a good conductor at frequency %d kHz, the skin depth is $\delta = %s\text{ mm}$. Using the good-conductor relation $v_p = \omega\delta$, compute the wave phase velocity inside the conductor in m/s. Round to 2 decimal places.`, fKhz, fmt1(delta)),
			ansStr,
			fmt.Sprintf(`With $\omega = 2\pi f = 2\pi(%d \times 10^3)$ rad/s and $\delta = %s \times 10^{-3}$ m, phase velocity is $v_p = \omega\delta = %s$ m/s.`, fKhz, fmt1(delta), ansStr),
			physicsMeta{
				unit: "m/s", dimension: "L T^-1",
				signConvention: "positive phase speed into conductor interior",
				coordinates:    "normal propagation axis inside good conductor",
				modelValidity:  "good-conductor limit Re(k) = Im(k) = 1/delta",
				limitingCase:   "v_p << c inside metals; v_p -> 0 as sigma -> infinity",
			},
			map[string]string{"f_kHz": strconv.Itoa(fKhz), "delta_mm": fmt1(delta)},
		)
	}
}

func genWaveguides(kp int) generator.Problem {
	switch kp {
	case 1:
		aMm10 := randRange(100, 850) // 10.0 to 85.0 mm (751 choices)
		aMm := float64(aMm10) / 10.0
		n100 := randRange(100, 220) // dielectric fill n = 1.00 to 2.20
		nIdx := float64(n100) / 100.0
		// f_10 in GHz = (c / (2 * n * a)) / 1e9 = 3e8 / (2 * nIdx * aMm * 1e-3) / 1e9 = 150 / (nIdx * aMm)
		f10Ghz := 150.0 / (nIdx * aMm)
		ansStr := fmt2(f10Ghz)
		return makeProblem("wave_wg_te10", kp,
			fmt.Sprintf(`A rectangular metallic waveguide of broad inner width $a = %s\text{ mm}$ is filled with a lossless dielectric of refractive index $n = %s$. Using $c = 3 \times 10^8\text{ m/s}$, compute the dominant $\text{TE}_{10}$ cutoff frequency $f_{10}$ in gigahertz (GHz). Round to 2 decimal places.`, fmt1(aMm), fmt2(nIdx)),
			ansStr,
			fmt.Sprintf(`For the dominant $\text{TE}_{10}$ mode, $f_{10} = c / (2 n a) = (3 \times 10^8) / (2(%s)(%s \times 10^{-3})) = %s$ GHz.`, fmt2(nIdx), fmt1(aMm), ansStr),
			physicsMeta{
				unit: "GHz", dimension: "T^-1",
				signConvention: "positive lowest propagating cutoff frequency",
				coordinates:    "rectangular waveguide cross section a x b (a > b)",
				modelValidity:  "ideal conducting walls filled with linear lossless dielectric",
				limitingCase:   "waves below f_10 decay evanescently; reduces to c/(2a) in vacuum",
			},
			map[string]string{"a_mm": fmt1(aMm), "n": fmt2(nIdx)},
		)
	case 2:
		aMm := randRange(20, 75)
		bMm := randRange(10, aMm-4)
		mMode := randRange(1, 3)
		nMode := randRange(1, 3)
		// air-filled f_mn in GHz = (c/2) * sqrt((m/a)^2 + (n/b)^2) / 1e9 = 150 * sqrt((m/aMm)^2 + (n/bMm)^2)
		fMn := 150.0 * math.Hypot(float64(mMode)/float64(aMm), float64(nMode)/float64(bMm))
		ansStr := fmt2(fMn)
		return makeProblem("wave_wg_temn", kp,
			fmt.Sprintf(`An air-filled rectangular waveguide has inner width $a = %d\text{ mm}$ and height $b = %d\text{ mm}$. Using $c = 3 \times 10^8\text{ m/s}$, compute the cutoff frequency of the $\text{TE}_{%d%d}$ mode in gigahertz (GHz). Round to 2 decimal places.`, aMm, bMm, mMode, nMode),
			ansStr,
			fmt.Sprintf(`Applying $f_{mn} = \frac{c}{2}\sqrt{(m/a)^2 + (n/b)^2}$ with $m = %d$, $n = %d$, $a = %d$ mm and $b = %d$ mm gives $f_{%d%d} = %s$ GHz.`, mMode, nMode, aMm, bMm, mMode, nMode, ansStr),
			physicsMeta{
				unit: "GHz", dimension: "T^-1",
				signConvention: "positive modal cutoff frequency",
				coordinates:    "rectangular cross section 0 <= x <= a, 0 <= y <= b",
				modelValidity:  "air-filled ideal conducting rectangular waveguide",
				limitingCase:   "reduces to c/(2a) when m = 1 and n = 0",
			},
			map[string]string{"a_mm": strconv.Itoa(aMm), "b_mm": strconv.Itoa(bMm), "m": strconv.Itoa(mMode), "n": strconv.Itoa(nMode)},
		)
	default:
		fc10 := randRange(25, 95) // 2.5 to 9.5 GHz
		fc := float64(fc10) / 10.0
		f10 := randRange(fc10+12, fc10+150) // strictly above cutoff
		freq := float64(f10) / 10.0
		// group velocity v_g in 10^8 m/s = 3.0 * sqrt(1 - (fc/f)^2)
		vg8 := 3.0 * math.Sqrt(1.0-(fc/freq)*(fc/freq))
		ansStr := fmt2(vg8)
		return makeProblem("wave_wg_vg", kp,
			fmt.Sprintf(`A microwave signal at frequency %s GHz propagates in a vacuum-filled rectangular waveguide mode whose cutoff frequency is $f_c = %s\text{ GHz}$. Using $c = 3 \times 10^8\text{ m/s}$, compute its group velocity $v_g$ in units of $10^8\text{ m/s}$. Round to 2 decimal places.`, fmt1(freq), fmt1(fc)),
			ansStr,
			fmt.Sprintf(`Waveguide dispersion gives $v_g = c\sqrt{1 - (f_c/f)^2} = 3\sqrt{1 - (%s/%s)^2} = %s \times 10^8$ m/s.`, fmt1(fc), fmt1(freq), ansStr),
			physicsMeta{
				unit: "10^8 m/s", dimension: "L T^-1",
				signConvention: "positive subluminal energy propagation speed along waveguide axis",
				coordinates:    "axial propagation coordinate z",
				modelValidity:  "propagating mode f > f_c in lossless vacuum waveguide",
				limitingCase:   "v_g -> 0 as f -> f_c+; v_g -> c as f >> f_c",
			},
			map[string]string{"f_GHz": fmt1(freq), "fc_GHz": fmt1(fc)},
		)
	}
}

func genResonantCavities(kp int) generator.Problem {
	switch kp {
	case 1:
		aMm := randRange(25, 85)
		bMm := randRange(20, 75)
		dMm := randRange(20, 75)
		// TE_101 or TM_111: pick p=1, m=1, n=1 (always valid for both TE and TM!)
		f111 := 150.0 * math.Sqrt(1.0/float64(aMm*aMm)+1.0/float64(bMm*bMm)+1.0/float64(dMm*dMm))
		ansStr := fmt2(f111)
		return makeProblem("wave_cav_f111", kp,
			fmt.Sprintf(`An evacuated rectangular conducting resonant cavity has interior dimensions $a = %d\text{ mm}$, $b = %d\text{ mm}$ and $d = %d\text{ mm}$. Using $c = 3 \times 10^8\text{ m/s}$, compute the resonant frequency $f_{111}$ of the $(1, 1, 1)$ mode in gigahertz (GHz). Round to 2 decimal places.`, aMm, bMm, dMm),
			ansStr,
			fmt.Sprintf(`Applying $f_{mnp} = \frac{c}{2}\sqrt{(m/a)^2 + (n/b)^2 + (p/d)^2}$ for $(1, 1, 1)$ gives $f_{111} = %s$ GHz.`, ansStr),
			physicsMeta{
				unit: "GHz", dimension: "T^-1",
				signConvention: "positive discrete standing-wave resonant frequency",
				coordinates:    "3D rectangular box 0 <= x <= a, 0 <= y <= b, 0 <= z <= d",
				modelValidity:  "ideal conducting walls enclosing vacuum",
				limitingCase:   "reduces to cubic cavity f_111 = sqrt(3) c / (2a) when a = b = d",
			},
			map[string]string{"a_mm": strconv.Itoa(aMm), "b_mm": strconv.Itoa(bMm), "d_mm": strconv.Itoa(dMm)},
		)
	case 2:
		fGhz10 := randRange(20, 120) // 2.0 to 12.0 GHz
		fGhz := float64(fGhz10) / 10.0
		uMj10 := randRange(10, 95) // 1.0 to 9.5 mJ
		uMj := float64(uMj10) / 10.0
		qFac := randRange(1000, 9500)
		// P_loss in kW = (2*pi * fGhz*1e9 * uMj*1e-3 / qFac) / 1e3 = 2*pi * fGhz * uMj * 1e3 / qFac
		pKw := 2.0 * math.Pi * fGhz * uMj * 1e3 / float64(qFac)
		ansStr := fmt2(pKw)
		return makeProblem("wave_cav_ploss", kp,
			fmt.Sprintf(`A microwave resonant cavity operates at $f_0 = %s\text{ GHz}$ with quality factor $Q = %d$ while storing electromagnetic energy $U = %s\text{ mJ}$. Compute the average wall power dissipation $P_{\text{loss}}$ in kilowatts (kW). Round to 2 decimal places.`, fmt1(fGhz), qFac, fmt1(uMj)),
			ansStr,
			fmt.Sprintf(`From $Q = \omega_0 U / P_{\text{loss}}$ with $\omega_0 = 2\pi f_0$, solving $P_{\text{loss}} = 2\pi f_0 U / Q$ yields %s kW.`, ansStr),
			physicsMeta{
				unit: "kW", dimension: "M L^2 T^-3",
				signConvention: "positive average ohmic wall power loss",
				coordinates:    "single cavity resonant mode at frequency f_0",
				modelValidity:  "high-Q resonant cavity (Q >> 1)",
				limitingCase:   "P_loss -> 0 as Q -> infinity (ideal lossless walls)",
			},
			map[string]string{"f0_GHz": fmt1(fGhz), "Q": strconv.Itoa(qFac), "U_mJ": fmt1(uMj)},
		)
	default:
		fMhz := randRange(400, 9500)
		qFac := randRange(500, 9500)
		// FWHM bandwidth in kHz = (fMhz * 1e6 / qFac) / 1e3 = 1000 * fMhz / qFac
		dfKhz := 1000.0 * float64(fMhz) / float64(qFac)
		ansStr := fmt2(dfKhz)
		return makeProblem("wave_cav_bandwidth", kp,
			fmt.Sprintf(`A resonant cavity tuned to $f_0 = %d\text{ MHz}$ has quality factor $Q = %d$. Compute its full-width at half-maximum (FWHM) resonance bandwidth $\Delta f$ in kilohertz (kHz). Round to 2 decimal places.`, fMhz, qFac),
			ansStr,
			fmt.Sprintf(`For a high-$Q$ resonance, $\Delta f = f_0 / Q = (%d \times 10^3\text{ kHz}) / %d = %s$ kHz.`, fMhz, qFac, ansStr),
			physicsMeta{
				unit: "kHz", dimension: "T^-1",
				signConvention: "positive FWHM spectral width",
				coordinates:    "frequency-domain Lorentzian resonance peak",
				modelValidity:  "high-Q cavity approximation Q >> 1",
				limitingCase:   "bandwidth shrinks to zero as Q -> infinity",
			},
			map[string]string{"f0_MHz": strconv.Itoa(fMhz), "Q": strconv.Itoa(qFac)},
		)
	}
}

func genRetardedPotentials(kp int) generator.Problem {
	switch kp {
	case 1:
		tNs := randRange(500, 4500)
		rM := randRange(15, 140)
		// delay in ns = (rM / 3e8) * 1e9 = rM * 10 / 3
		trNs := float64(tNs) - float64(rM)*10.0/3.0
		ansStr := fmt2(trNs)
		return makeProblem("wave_ret_time", kp,
			fmt.Sprintf(`An observer located %d m from a localized electromagnetic source records a field measurement at laboratory time $t = %d\text{ ns}$. Using $c = 3 \times 10^8\text{ m/s}$, compute the retarded time $t_r$ at the source in nanoseconds (ns). Round to 2 decimal places.`, rM, tNs),
			ansStr,
			fmt.Sprintf(`Causal light-travel delay is $r/c = %d / (3 \times 10^8) = %s$ ns, so $t_r = t - r/c = %d - %s = %s$ ns.`, rM, fmt2(float64(rM)*10.0/3.0), tNs, fmt2(float64(rM)*10.0/3.0), ansStr),
			physicsMeta{
				unit: "ns", dimension: "T",
				signConvention: "retarded time t_r = t - R/c strictly precedes observation time t",
				coordinates:    "Euclidean separation R between source and observer in vacuum",
				modelValidity:  "causal light-cone propagation in Lorenz gauge",
				limitingCase:   "t_r -> t as R -> 0 (instantaneous static limit)",
			},
			map[string]string{"r_m": strconv.Itoa(rM), "t_ns": strconv.Itoa(tNs)},
		)
	case 2:
		// Compact source Q(t) = qRate * t (in nC, with t in ns -> qRate in nC/ns = A) for t >= 0
		// At observation time t_ns and distance r_m, t_r = t_ns - r_m * 10/3 > 0, Q(t_r) = qRate * t_r (nC), V = 9e9 * (Q_nC * 1e-9) / r_m = 9 * Q_nC / r_m
		rM := randRange(12, 90)
		delayNs := int(math.Ceil(float64(rM) * 10.0 / 3.0))
		tNs := randRange(delayNs+15, delayNs+250)
		qRate := randRange(2, 25) // nC per ns
		trNs := float64(tNs) - float64(rM)*10.0/3.0
		vVolt := 9.0 * float64(qRate) * trNs / float64(rM)
		ansStr := fmt2(vVolt)
		return makeProblem("wave_ret_scalar_v", kp,
			fmt.Sprintf(`A compact source at the origin ramps its net charge linearly as $Q(t) = %d t\text{ nC}$ for $t \ge 0$ (with $t$ in nanoseconds). Using $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$ and $c = 3 \times 10^8\text{ m/s}$, compute the retarded scalar potential $V(r, t)$ at distance $r = %d\text{ m}$ and time $t = %d\text{ ns}$ in volts. Round to 2 decimal places.`, qRate, rM, tNs),
			ansStr,
			fmt.Sprintf(`Retarded time is $t_r = %d - %d/(0.3) = %s$ ns, giving $Q(t_r) = %s$ nC and $V = k_e Q(t_r)/r = %s$ V.`, tNs, rM, fmt2(trNs), fmt2(float64(qRate)*trNs), ansStr),
			physicsMeta{
				unit: "V", dimension: "M L^2 T^-3 I^-1",
				signConvention: "positive retarded scalar potential from positive source charge",
				coordinates:    "radial distance r from compact source at origin",
				modelValidity:  "Lorenz-gauge retarded scalar potential for compact source r >> d",
				limitingCase:   "V = 0 for all t <= r/c before causal news arrives",
			},
			map[string]string{"qRate_nCns": strconv.Itoa(qRate), "r_m": strconv.Itoa(rM), "t_ns": strconv.Itoa(tNs)},
		)
	default:
		freqMhz := randRange(15, 450)
		rM := randRange(10, 150)
		// delay phase delta_phi = 2 * pi * f * r / c = 2*pi * (freqMhz*1e6) * rM / 3e8 = 2*pi * freqMhz * rM / 300
		dPhi := 2.0 * math.Pi * float64(freqMhz*rM) / 300.0
		ansStr := fmt2(dPhi)
		return makeProblem("wave_ret_phase", kp,
			fmt.Sprintf(`A harmonic current source oscillates at frequency %d MHz in vacuum. Using $c = 3 \times 10^8\text{ m/s}$, compute the causal propagation phase lag $\Delta\phi = \omega r / c$ experienced by the retarded vector potential at distance $r = %d\text{ m}$ in radians. Round to 2 decimal places.`, freqMhz, rM),
			ansStr,
			fmt.Sprintf(`With $\omega = 2\pi(%d \times 10^6)$ rad/s, the retardation phase lag is $\Delta\phi = \omega r / c = 2\pi(%d)(%d)/300 = %s$ rad.`, freqMhz, freqMhz, rM, ansStr),
			physicsMeta{
				unit: "rad", dimension: "1",
				signConvention: "positive phase delay kr = omega r / c",
				coordinates:    "radial separation r in vacuum",
				modelValidity:  "harmonic localized source in Lorenz gauge",
				limitingCase:   "Delta phi << 1 defines the quasistatic near-field regime r << lambda",
			},
			map[string]string{"f_MHz": strconv.Itoa(freqMhz), "r_m": strconv.Itoa(rM)},
		)
	}
}

func genDipoleRadiation(kp int) generator.Problem {
	switch kp {
	case 1:
		// Oscillating dipole power scaling & exact formula: <P> = mu0 * p0^2 * omega^4 / (12 pi c)
		// Take p0 in nC*m (10..150), omega in 10^9 rad/s (1.0..9.0 -> w10 = 10..90)
		// <P> in mW = (4*pi*1e-7) * (p0*1e-9)^2 * (w*1e9)^4 / (12*pi*3e8) * 1e3 = (1e-7 * p0^2 * w^4 * 1e18 / 9e8) * 1e3 = p0^2 * w^4 * 1e5 / 9? Wait!
		// Let's compute carefully: 4*pi*1e-7 / (12*pi*3e8) = 1e-7 / (9e8) = (1/9)*1e-15.
		// p0^2 = p0_nCm^2 * 1e-18. w^4 = w_G^4 * 1e36.
		// Product = (1/9) * 1e-15 * 1e-18 * 1e36 * p0_nCm^2 * w_G^4 = (1/9) * 1e3 * p0_nCm^2 * w_G^4 W! That's kW if p0~10, w~1.
		// Let's use p0 in pC*m (10..180 -> 1e-12 C*m) and omega in 10^9 rad/s (1.0..8.0):
		// p0^2 * 1e-24 * w^4 * 1e36 * (1/9)*1e-15 = (1/9) * 1e-3 * p0^2 * w^4 W = (1/9) * p0^2 * w^4 mW!
		// Check: p0 = 30 pC*m, w = 2e9 rad/s -> (1/9)*900*16 = 1600 mW = 1.6 W! Super realistic and clean!
		pPcm := randRange(10, 140)
		w10 := randRange(10, 65) // 1.0 to 6.5 x 10^9 rad/s
		wG := float64(w10) / 10.0
		pMw := (constMu0 * math.Pow(float64(pPcm)*1e-12, 2) * math.Pow(wG*1e9, 4) / (12.0 * math.Pi * constC)) * 1e3
		ansStr := fmt2(pMw)
		return makeProblem("wave_dip_power", kp,
			fmt.Sprintf(`An oscillating electric dipole in vacuum has dipole moment amplitude $p_0 = %d\text{ pC}\cdot\text{m}$ and angular frequency $\omega = %s \times 10^9\text{ rad/s}$. Using $\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$ and $c = 3 \times 10^8\text{ m/s}$, compute its time-averaged radiated power $\langle P \rangle$ in milliwatts (mW). Round to 2 decimal places.`, pPcm, fmt1(wG)),
			ansStr,
			fmt.Sprintf(`Dipole radiation power is $\langle P \rangle = \mu_0 p_0^2 \omega^4 / (12\pi c) = %s$ mW.`, ansStr),
			physicsMeta{
				unit: "mW", dimension: "M L^2 T^-3",
				signConvention: "positive time-averaged total power radiated across a distant sphere",
				coordinates:    "far radiation zone integrated over all solid angles",
				modelValidity:  "ideal oscillating electric dipole d << lambda in vacuum",
				limitingCase:   "scales as omega^4 (Rayleigh scattering law); vanishes in static limit omega -> 0",
			},
			map[string]string{"p0_pCm": strconv.Itoa(pPcm), "omega_1e9": fmt1(wG)},
		)
	case 2:
		// Short Hertzian dipole radiation resistance R_rad = 80 * pi^2 * (d/lambda)^2 and power = 0.5 * I0^2 * R_rad
		// d in cm (5..45), lambda in m (2.0..12.0 -> lam10 = 20..120), I0 in A (1.0..10.0 -> i10 = 10..100)
		dCm := randRange(5, 45)
		lam10 := randRange(25, 120) // 2.5 to 12.0 m so d << lambda
		lam := float64(lam10) / 10.0
		i10 := randRange(10, 95)
		i0 := float64(i10) / 10.0
		ratio := (float64(dCm) * 1e-2) / lam
		rRad := 80.0 * math.Pi * math.Pi * ratio * ratio
		pAvg := 0.5 * i0 * i0 * rRad
		ansStr := fmt2(pAvg)
		return makeProblem("wave_dip_antenna", kp,
			fmt.Sprintf(`A short Hertzian dipole antenna of length %d cm carries uniform peak current $I_0 = %s\text{ A}$ at wavelength $\lambda = %s\text{ m}$. Using $R_{\text{rad}} = 80\pi^2(d/\lambda)^2\,\Omega$, compute its time-averaged radiated power in watts. Round to 2 decimal places.`, dCm, fmt1(i0), fmt1(lam)),
			ansStr,
			fmt.Sprintf(`With $d/\lambda = %s$, radiation resistance is $R_{\text{rad}} = 80\pi^2(d/\lambda)^2 = %s$ $\Omega$, so $\langle P \rangle = \frac{1}{2} I_0^2 R_{\text{rad}} = %s$ W.`, fmt2(ratio), fmt2(rRad), ansStr),
			physicsMeta{
				unit: "W", dimension: "M L^2 T^-3",
				signConvention: "positive average radiated power",
				coordinates:    "short center-fed dipole antenna of length d << lambda",
				modelValidity:  "uniform-current Hertzian dipole approximation d << lambda",
				limitingCase:   "R_rad -> 0 quadratically as d/lambda -> 0",
			},
			map[string]string{"d_cm": strconv.Itoa(dCm), "I0_A": fmt1(i0), "lambda_m": fmt1(lam)},
		)
	default:
		// Larmor power: P = mu0 * q^2 * a^2 / (6 pi c) = (2/9)*1e-15 * q^2 * a^2 W
		// Use q in nC (2..45) and a in 10^15 m/s^2 (2..35):
		// P in mW = (2/9)*1e-15 * (q^2 * 1e-18) * (a^2 * 1e30) * 1e3 = (2/9) * q^2 * a^2 mW!
		// Wait: check exponents: 1e-15 * 1e-18 * 1e30 = 1e-3 W = 1 mW! Exact!
		qNc := randRange(2, 40)
		a15 := randRange(2, 35)
		pMw := (constMu0 * math.Pow(float64(qNc)*1e-9, 2) * math.Pow(float64(a15)*1e15, 2) / (6.0 * math.Pi * constC)) * 1e3
		ansStr := fmt2(pMw)
		return makeProblem("wave_dip_larmor", kp,
			fmt.Sprintf(`A non-relativistic charged particle carrying $q = %d\text{ nC}$ undergoes instantaneous acceleration $a = %d \times 10^{15}\text{ m/s}^2$ in vacuum. Using $\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$ and $c = 3 \times 10^8\text{ m/s}$, compute the instantaneous Larmor radiated power in milliwatts (mW). Round to 2 decimal places.`, qNc, a15),
			ansStr,
			fmt.Sprintf(`Larmor's formula gives $P = \mu_0 q^2 a^2 / (6\pi c) = %s$ mW.`, ansStr),
			physicsMeta{
				unit: "mW", dimension: "M L^2 T^-3",
				signConvention: "positive total instantaneous radiated power",
				coordinates:    "non-relativistic accelerating point charge in vacuum",
				modelValidity:  "non-relativistic Larmor limit v << c",
				limitingCase:   "P = 0 for uniform velocity (a = 0); relativistic speeds require Lienard correction",
			},
			map[string]string{"q_nC": strconv.Itoa(qNc), "a_1e15": strconv.Itoa(a15)},
		)
	}
}

func genFieldTensor(kp int) generator.Problem {
	switch kp {
	case 1:
		vKv := randRange(15, 240)
		dMm := randRange(2, 45)
		ey := (float64(vKv) * 1e3) / (float64(dMm) * 1e-3)
		f02MtVal := (ey / constC) * 1e3
		ansStr := fmt2(f02MtVal)
		return makeProblem("wave_tensor_f02", kp,
			fmt.Sprintf(`A parallel-plate gap of width %d mm held at %d kV establishes a uniform electric field along $+\hat{\mathbf{y}}$ in vacuum. Using metric signature $(-, +, +, +)$ with $F^{02} = E_y / c$ and $c = 3 \times 10^8\text{ m/s}$, compute the Faraday tensor component $F^{02}$ in milliteslas (mT). Round to 2 decimal places.`, dMm, vKv),
			ansStr,
			fmt.Sprintf(`The electric field is $E_y = V/d = (%d \times 10^3)/(%d \times 10^{-3})$ V/m, so $F^{02} = E_y / c = %s$ mT.`, vKv, dMm, ansStr),
			physicsMeta{
				unit: "mT", dimension: "M T^-2 I^-1",
				signConvention: "signature (-,+,+,+) gives F^{0i} = +E_i / c and F^{mu nu} = -F^{nu mu}",
				coordinates:    "Minkowski spacetime (ct, x, y, z)",
				modelValidity:  "special relativistic Faraday tensor in flat spacetime",
				limitingCase:   "F^{02} -> 0 when E_y -> 0; F^{20} = -F^{02}",
			},
			map[string]string{"d_mm": strconv.Itoa(dMm), "V_kV": strconv.Itoa(vKv)},
		)
	case 2:
		// Boost along +x at beta = bPct/100 (0.15 to 0.90), E_y in kV/m (10..250), B_z in mT (1..25)
		// E_y' = gamma * (E_y - v * B_z) in kV/m
		bPct := randRange(15, 90)
		beta := float64(bPct) / 100.0
		gamma := 1.0 / math.Sqrt(1.0-beta*beta)
		eyKv := randRange(20, 350)
		bzUt := randRange(100, 3500) // uT -> v * B_z in kV/m = (beta * 3e8) * (bzUt * 1e-6) / 1e3 = 0.3 * beta * bzUt
		eyPrime := gamma * (float64(eyKv) - 0.3*beta*float64(bzUt))
		ansStr := fmt2(eyPrime)
		return makeProblem("wave_tensor_boost_e", kp,
			fmt.Sprintf(`In frame $S$, a uniform field has $E_y = %d\text{ kV/m}$ and $B_z = %d\,\mu\text{T}$. Inertial frame $S'$ moves along $+x$ at speed $v = %s c$ ($c = 3 \times 10^8\text{ m/s}$). Compute the transformed electric field component $E_y'$ in frame $S'$ in kV/m. Round to 2 decimal places.`, eyKv, bzUt, fmt2(beta)),
			ansStr,
			fmt.Sprintf(`With $\gamma = 1/\sqrt{1 - %s^2} = %s$ and $v B_z = %s$ kV/m, the Lorentz field transformation gives $E_y' = \gamma(E_y - v B_z) = %s$ kV/m.`, fmt2(beta), fmt2(gamma), fmt2(0.3*beta*float64(bzUt)), ansStr),
			physicsMeta{
				unit: "kV/m", dimension: "M L T^-3 I^-1",
				signConvention: "frame S' boosted along +x gives E_y' = gamma(E_y - v B_z)",
				coordinates:    "standard Lorentz boost along +x axis",
				modelValidity:  "special relativity in inertial frames (|beta| < 1)",
				limitingCase:   "reduces to motional field E_y - v B_z for beta << 1",
			},
			map[string]string{"Ey_kVm": strconv.Itoa(eyKv), "Bz_uT": strconv.Itoa(bzUt), "beta": fmt2(beta)},
		)
	default:
		// Combined longitudinal (unchanged) + transverse (boosted) magnitude:
		// Frame S has E_x (kV/m) and E_y (kV/m), B = 0. Boost along +x at beta: E_x' = E_x, E_y' = gamma * E_y -> |E'| = sqrt(E_x^2 + (gamma E_y)^2)
		exKv := randRange(15, 220)
		eyKv := randRange(15, 220)
		bPct := randRange(15, 88)
		beta := float64(bPct) / 100.0
		gamma := 1.0 / math.Sqrt(1.0-beta*beta)
		ePrimeMag := math.Hypot(float64(exKv), gamma*float64(eyKv))
		ansStr := fmt2(ePrimeMag)
		return makeProblem("wave_tensor_longitudinal", kp,
			fmt.Sprintf(`In frame $S$, a purely electric field ($\mathbf{B} = \mathbf{0}$) has components $E_x = %d\text{ kV/m}$ and $E_y = %d\text{ kV/m}$. Frame $S'$ moves along $+x$ at speed $v = %s c$. Using $E_x' = E_x$ and $E_y' = \gamma E_y$, compute the total electric field magnitude $|\mathbf{E}'|$ measured in $S'$ in kV/m. Round to 2 decimal places.`, exKv, eyKv, fmt2(beta)),
			ansStr,
			fmt.Sprintf(`Longitudinal $E_x' = %d$ kV/m is invariant while transverse $E_y' = \gamma E_y = %s$ kV/m ($\gamma = %s$). Thus $|\mathbf{E}'| = \sqrt{(E_x')^2 + (E_y')^2} = %s$ kV/m.`, exKv, fmt2(gamma*float64(eyKv)), fmt2(gamma), ansStr),
			physicsMeta{
				unit: "kV/m", dimension: "M L T^-3 I^-1",
				signConvention: "positive magnitude with E_parallel invariant and E_perp scaled by gamma",
				coordinates:    "boost along x-axis from pure-electric rest frame",
				modelValidity:  "special relativistic Lorentz boost with B = 0 in frame S",
				limitingCase:   "|E'| -> |E| as beta -> 0; longitudinal component never acquires gamma",
			},
			map[string]string{"Ex_kVm": strconv.Itoa(exKv), "Ey_kVm": strconv.Itoa(eyKv), "beta": fmt2(beta)},
		)
	}
}

func genCovariantMaxwell(kp int) generator.Problem {
	switch kp {
	case 1:
		// First Lorentz invariant B^2 - E^2/c^2 in T^2 (or mT^2):
		// Give E in MV/m (30..900 -> E/c in T = E_MV / 300 -> in mT = E_MV * 10 / 3) and B in T (0.5..9.5 -> b10 = 5..95)
		eMvm := randRange(30, 900)
		b10 := randRange(5, 95)
		bT := float64(b10) / 10.0
		ecT := float64(eMvm) * 1e6 / constC
		inv1 := bT*bT - ecT*ecT
		ansStr := fmt2(inv1)
		return makeProblem("wave_cov_inv1", kp,
			fmt.Sprintf(`In an inertial frame, uniform fields have magnitudes $E = %d\text{ MV/m}$ and $B = %s\text{ T}$. Using $c = 3 \times 10^8\text{ m/s}$, compute the first Lorentz field invariant $B^2 - E^2 / c^2$ in $\text{T}^2$. Round to 2 decimal places.`, eMvm, fmt1(bT)),
			ansStr,
			fmt.Sprintf(`Converting $E/c = (%d \times 10^6)/(3 \times 10^8) = %s$ T gives $B^2 - E^2/c^2 = (%s)^2 - (%s)^2 = %s$ $\text{T}^2$.`, eMvm, fmt2(ecT), fmt1(bT), fmt2(ecT), ansStr),
			physicsMeta{
				unit: "T^2", dimension: "M^2 T^-4 I^-2",
				signConvention: "positive invariant denotes magnetic-dominated field; negative denotes electric-dominated",
				coordinates:    "Lorentz scalar (1/2) F_{mu nu} F^{mu nu}",
				modelValidity:  "exact special relativistic invariant across all inertial frames",
				limitingCase:   "vanishes identically for a vacuum plane electromagnetic wave (E = c B)",
			},
			map[string]string{"E_MVm": strconv.Itoa(eMvm), "B_T": fmt1(bT)},
		)
	case 2:
		// Second pseudoscalar invariant I_2 = E dot B in kV*T/m = Ex*Bx + Ey*By + Ez*Bz
		ex := randNonZero(-45, 45)
		ey := randNonZero(-45, 45)
		bx10 := randNonZero(-40, 40)
		by10 := randNonZero(-40, 40)
		bx := float64(bx10) / 10.0
		by := float64(by10) / 10.0
		inv2 := float64(ex)*bx + float64(ey)*by
		ansStr := fmt2(inv2)
		return makeProblem("wave_cov_inv2", kp,
			fmt.Sprintf(`In an inertial frame, the electromagnetic fields are $\mathbf{E} = \bigl((%d)\hat{\mathbf{x}} + (%d)\hat{\mathbf{y}}\bigr)\text{ kV/m}$ and $\mathbf{B} = \bigl((%s)\hat{\mathbf{x}} + (%s)\hat{\mathbf{y}}\bigr)\text{ T}$. Compute the Lorentz pseudoscalar invariant $\mathbf{E}\cdot\mathbf{B}$ in $\text{kV}\cdot\text{T/m}$. Round to 2 decimal places.`, ex, ey, fmt1(bx), fmt1(by)),
			ansStr,
			fmt.Sprintf(`Evaluating the dot product gives $\mathbf{E}\cdot\mathbf{B} = (%d)(%s) + (%d)(%s) = %s$ $\text{kV}\cdot\text{T/m}$, identical in all boosted frames.`, ex, fmt1(bx), ey, fmt1(by), ansStr),
			physicsMeta{
				unit: "kV T/m", dimension: "M^2 L T^-5 I^-2",
				signConvention: "signed pseudoscalar invariant unchanged under proper Lorentz boosts",
				coordinates:    "Cartesian field components at a spacetime point",
				modelValidity:  "exact relativistic pseudoscalar invariant from dual tensor contraction",
				limitingCase:   "E dot B = 0 is a necessary condition to boost away either E or B",
			},
			map[string]string{"Ex_kVm": strconv.Itoa(ex), "Ey_kVm": strconv.Itoa(ey), "Bx_T": fmt1(bx), "By_T": fmt1(by)},
		)
	default:
		// Four-current Lorentz boost of charge density: rho' = gamma * (rho - (v/c^2) J_x)
		// Take rho in uC/m^3 (-20..80), J_x in MA/m^2 (10..250 -> 1e6 A/m^2), beta = bPct/100 (0.15..0.85)
		// (v/c^2) J_x = (beta / 3e8) * (Jx * 1e6) = (beta * Jx / 300) C/m^3 = (beta * Jx / 300) * 1e6 uC/m^3 -> wait, let's use J_x in kA/m^2 (10..450)!
		// (beta / 3e8) * (Jx_kA * 1e3) * 1e6 uC/m^3 = beta * Jx_kA * 10 / 3 uC/m^3!
		// Check: beta = 0.6, Jx = 300 kA/m^2 -> 0.6 * 300 * 10 / 3 = 600 uC/m^3? No: 0.6 / 3e8 * 3e5 = 6e-4 C/m^3 = 600 uC/m^3! Exact!
		// Let's use rho in uC/m^3 (10..400), Jx in kA/m^2 (15..350), beta in 0.15..0.85.
		rhoUc := randRange(10, 400)
		jxKa := randRange(15, 350)
		bPct := randRange(15, 85)
		beta := float64(bPct) / 100.0
		gamma := 1.0 / math.Sqrt(1.0-beta*beta)
		rhoPrime := gamma * (float64(rhoUc) - (beta*float64(jxKa)*1e3/constC)*1e6)
		ansStr := fmt2(rhoPrime)
		return makeProblem("wave_cov_four_current", kp,
			fmt.Sprintf(`A steady beam in frame $S$ carries charge density $\rho = %d\,\mu\text{C/m}^3$ and current density $J_x = %d\text{ kA/m}^2$ along $+x$. Frame $S'$ moves along $+x$ at speed $v = %s c$ ($c = 3 \times 10^8\text{ m/s}$). Compute the transformed charge density $\rho'$ measured in $S'$ in $\mu\text{C/m}^3$. Round to 2 decimal places.`, rhoUc, jxKa, fmt2(beta)),
			ansStr,
			fmt.Sprintf(`Transforming the four-current $J^\mu = (c\rho, \mathbf{J})$ with $\gamma = %s$ yields $\rho' = \gamma(\rho - v J_x / c^2) = %s$ $\mu\text{C/m}^3$.`, fmt2(gamma), ansStr),
			physicsMeta{
				unit: "uC/m^3", dimension: "I T L^-3",
				signConvention: "signed charge density in boosted inertial frame S'",
				coordinates:    "Lorentz boost along +x axis of four-current J^mu",
				modelValidity:  "exact special relativistic transformation of four-current",
				limitingCase:   "neutral wire (rho = 0, J_x != 0) acquires nonzero rho' = -gamma v J_x / c^2",
			},
			map[string]string{"rho_uCm3": strconv.Itoa(rhoUc), "Jx_kAm2": strconv.Itoa(jxKa), "beta": fmt2(beta)},
		)
	}
}
